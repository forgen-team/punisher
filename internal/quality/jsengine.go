package quality

import (
	"errors"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/dop251/goja"
)

// jsConsole collects what the code prints, formatted as Node does. unknown is
// set when a value has no formatting here (the run is then not compared).
type jsConsole struct {
	vm      *goja.Runtime
	out     strings.Builder
	unknown bool
}

func (c *jsConsole) install() error {
	o := c.vm.NewObject()
	for _, name := range []string{"log", "info", "debug", "warn", "error"} {
		if err := o.Set(name, c.print); err != nil {
			return err
		}
	}
	return c.vm.Set("console", o)
}

func (c *jsConsole) print(call goja.FunctionCall) goja.Value {
	parts := make([]string, len(call.Arguments))
	for i, a := range call.Arguments {
		if s, ok := a.Export().(string); ok {
			parts[i] = s
			c.unknown = c.unknown || (i == 0 && len(call.Arguments) > 1 && strings.Contains(s, "%"))
			continue
		}
		parts[i] = c.inspect(a, 0)
	}
	c.out.WriteString(strings.Join(parts, " ") + "\n")
	if c.out.Len() > jsMaxOutput {
		c.vm.Interrupt("output limit")
	}
	return goja.Undefined()
}

// Node prints nested values to this depth and this many array items.
const (
	inspectDepth = 2
	inspectItems = 100
)

var jsIdentRe = regexp.MustCompile(`^[A-Za-z_$][\w$]*$`)

func (c *jsConsole) inspect(v goja.Value, depth int) string {
	o, isObject := v.(*goja.Object)
	if !isObject {
		return c.primitive(v)
	}
	ctor := ""
	if f, ok := o.Get("constructor").(*goja.Object); ok {
		ctor = f.Get("name").String()
	}
	if depth > inspectDepth || ctor == "" || len(o.Keys()) > inspectItems {
		c.unknown = true
		return ""
	}
	switch o.ClassName() {
	case "Array":
		return c.array(o, depth)
	case "Object":
		if ctor == "Object" {
			return c.fields(o, depth)
		}
		if ctor != "Map" && ctor != "Set" && !strings.HasPrefix(ctor, "Weak") {
			return ctor + " " + c.fields(o, depth)
		}
	}
	c.unknown = true
	return ""
}

func (c *jsConsole) primitive(v goja.Value) string {
	switch x := v.Export().(type) {
	case string:
		c.unknown = c.unknown || strings.ContainsAny(x, "'\n\\")
		return "'" + x + "'"
	case float64:
		if x == 0 && math.Signbit(x) {
			return "-0"
		}
	case nil, bool, int64:
	default: // bigint, symbol
		c.unknown = true
	}
	return v.String()
}

func (c *jsConsole) array(o *goja.Object, depth int) string {
	keys := o.Keys()
	if int64(len(keys)) != o.Get("length").ToInteger() { // holes or extra fields
		c.unknown = true
		return ""
	}
	items := make([]string, len(keys))
	for i, k := range keys {
		items[i] = c.inspect(o.Get(k), depth+1)
	}
	if len(items) == 0 {
		return "[]"
	}
	return "[ " + strings.Join(items, ", ") + " ]"
}

func (c *jsConsole) fields(o *goja.Object, depth int) string {
	keys := o.Keys()
	if len(keys) == 0 {
		return "{}"
	}
	items := make([]string, len(keys))
	for i, k := range keys {
		name := k
		if !jsIdentRe.MatchString(k) {
			name = "'" + k + "'"
		}
		items[i] = name + ": " + c.inspect(o.Get(k), depth+1)
	}
	return "{ " + strings.Join(items, ", ") + " }"
}

// jsTimers is setTimeout/setInterval on a virtual clock: callbacks run in time
// order without waiting.
type jsTimers struct {
	vm    *goja.Runtime
	queue []jsTimer
	now   float64
	next  int64
}

type jsTimer struct {
	id     int64
	at     float64
	every  float64 // > 0 = interval
	fn     goja.Callable
	params []goja.Value
}

var errTooManyTimers = errors.New("too many timers")

func (t *jsTimers) install() error {
	add := func(repeat bool) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			fn, ok := goja.AssertFunction(call.Argument(0))
			if !ok {
				panic(t.vm.NewTypeError("callback is not a function"))
			}
			delay := math.Max(1, call.Argument(1).ToFloat())
			if math.IsNaN(delay) {
				delay = 1
			}
			t.next++
			tm := jsTimer{id: t.next, at: t.now + delay, fn: fn}
			if repeat {
				tm.every = delay
			}
			if len(call.Arguments) > 2 {
				tm.params = call.Arguments[2:]
			}
			t.queue = append(t.queue, tm)
			return t.vm.ToValue(tm.id)
		}
	}
	remove := func(id int64) { t.drop(id) }
	return errors.Join(t.vm.Set("setTimeout", add(false)), t.vm.Set("setInterval", add(true)),
		t.vm.Set("clearTimeout", remove), t.vm.Set("clearInterval", remove))
}

func (t *jsTimers) drop(id int64) {
	for i, x := range t.queue {
		if x.id == id {
			t.queue = append(t.queue[:i:i], t.queue[i+1:]...)
			return
		}
	}
}

// drain runs the timers until none is left.
func (t *jsTimers) drain() error {
	for n := 0; len(t.queue) > 0; n++ {
		if n == jsMaxTimers {
			return errTooManyTimers
		}
		sort.SliceStable(t.queue, func(i, j int) bool { return t.queue[i].at < t.queue[j].at })
		tm := t.queue[0]
		t.now = tm.at
		if tm.every > 0 {
			t.queue[0].at += tm.every
		} else {
			t.queue = t.queue[1:]
		}
		if _, err := tm.fn(goja.Undefined(), tm.params...); err != nil {
			return err
		}
	}
	return nil
}
