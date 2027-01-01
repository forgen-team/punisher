import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { createPortal } from "react-dom";
import { ChevronDown, X } from "lucide-react";
import { IconButton, Sheet, useMediaQuery } from "@forgen-team/ui";
import { cn, focusRing } from "@/src/shared/lib/cn";
import { useFocusTrap } from "@/src/shared/lib/useFocusTrap";
import { useT } from "@/src/shared/i18n";
import { messages } from "./i18n";
import { placeOverlay, type OverlayPlacement } from "./overlayPlacement";
import { portalRoot } from "@/src/shared/config/runtime";
import { eventWithin } from "@/src/shared/lib/dom-root";

/** 읽기 위치를 기준으로 붙일 사각형(문서 좌표가 아니라 getBoundingClientRect 값). */
export interface OverlayAnchor {
  top: number;
  bottom: number;
  left: number;
  right: number;
}

export function toOverlayAnchor(rect: DOMRect): OverlayAnchor {
  return { top: rect.top, bottom: rect.bottom, left: rect.left, right: rect.right };
}

interface ReadingOverlayProps {
  open: boolean;
  onClose: () => void;
  /** 데스크톱 팝오버를 붙일 위치(열 때의 뷰포트 좌표) */
  anchor: OverlayAnchor | null;
  title: ReactNode;
  description?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  /** 모바일 시트 본문 높이 — fit: 내용만큼(최대 60dvh) · half: 늘 화면 절반쯤(위에 고른 문장이 보이게) */
  sheetSize?: "fit" | "half";
}

const POPOVER_WIDTH = 380;
const GAP = 8;
const MARGIN = 12;

/** CSS 변수로 잡힌 고정 바 높이(px). calc·env 도 실제 값으로 잰다. */
function insetPx(variable: string): number {
  const probe = document.createElement("div");
  probe.style.cssText = `position:absolute;visibility:hidden;height:var(${variable},0px)`;
  document.body.append(probe);
  const height = probe.offsetHeight;
  probe.remove();
  return height;
}

/**
 * 설명 본문 — 다 들어가면 그대로 보이고, 넘칠 때만 패널 안에서 스크롤한다. 넘치는 동안 아래쪽에 페이드와 '아래로 이어져요'를 보여
 * 잘린 건지 스크롤되는 건지 구분되게 하고, 끝까지 내리면 없앤다.
 */
function OverlayBody({ scrollRef, contentRef, labelId, children }: { scrollRef: RefObject<HTMLDivElement>; contentRef: RefObject<HTMLDivElement>; labelId: string; children: ReactNode }) {
  const t = useT(messages);
  const [more, setMore] = useState(false);
  // 탭 정지는 '넘치는가'로만 정한다. 끝까지 내렸다고 없애면 포커스가 body 로 빠져 Esc·Tab 이 먹지 않는다.
  const [overflowing, setOverflowing] = useState(false);

  useEffect(() => {
    const scroller = scrollRef.current;
    const content = contentRef.current;
    if (!scroller || !content) { return undefined; }
    const update = () => {
      setOverflowing(scroller.scrollHeight - scroller.clientHeight > 4);
      setMore(scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight > 4);
    };
    update();
    scroller.addEventListener("scroll", update, { passive: true });
    const observer = new ResizeObserver(update);
    observer.observe(scroller);
    observer.observe(content);
    return () => {
      scroller.removeEventListener("scroll", update);
      observer.disconnect();
    };
  }, [scrollRef, contentRef]);

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      {/* 넘칠 때만 탭 정지 — 키보드로도 끝까지 읽을 수 있게 */}
      <div
        ref={scrollRef}
        tabIndex={overflowing ? 0 : undefined}
        role={overflowing ? "region" : undefined}
        aria-labelledby={overflowing ? labelId : undefined}
        className={cn("min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 pb-4 pt-2", focusRing)}
      >
        <div ref={contentRef}>{children}</div>
      </div>
      {more && (
        <div aria-hidden="true" className="pointer-events-none absolute inset-x-0 bottom-0 flex h-[min(4rem,25%)] items-end justify-center bg-gradient-to-t from-canvas-elevated from-45% to-transparent pb-2">
          <span className="inline-flex items-center gap-1 text-xs font-medium text-fg-secondary">
            <ChevronDown className="size-3.5" />{t.continuesBelow}
          </span>
        </div>
      )}
    </div>
  );
}

/** 데스크톱: 화면 안에 다 들어가는 쪽에 붙인다. 문서 좌표로 바꿔 두어 스크롤해도 대상과 함께 움직인다. */
function usePlacement(anchor: OverlayAnchor | null, panelRef: RefObject<HTMLElement>, scrollRef: RefObject<HTMLElement>, contentRef: RefObject<HTMLElement>): OverlayPlacement | null {
  const [placement, setPlacement] = useState<OverlayPlacement | null>(null);
  useLayoutEffect(() => {
    const panel = panelRef.current;
    const scroller = scrollRef.current;
    const content = contentRef.current;
    if (!anchor || !panel || !scroller || !content) { return undefined; }
    const openedAtY = window.scrollY;
    const place = () => {
      const shift = window.scrollY - openedAtY;
      const next = placeOverlay({
        anchor: { top: anchor.top - shift, bottom: anchor.bottom - shift, left: anchor.left },
        naturalHeight: panel.offsetHeight - scroller.clientHeight + scroller.scrollHeight,
        width: POPOVER_WIDTH, viewportW: document.documentElement.clientWidth, viewportH: window.innerHeight,
        topInset: insetPx("--app-header-offset"), bottomInset: insetPx("--app-bottom-offset"), gap: GAP, margin: MARGIN,
      });
      setPlacement({ ...next, top: next.top + window.scrollY, left: next.left + window.scrollX });
    };
    place();
    const observer = new ResizeObserver(place);
    observer.observe(content);
    observer.observe(panel);
    window.addEventListener("resize", place);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", place);
    };
  }, [anchor, panelRef, scrollRef, contentRef]);
  return placement;
}

type PopoverProps = Omit<ReadingOverlayProps, "open" | "sheetSize">;

/** 데스크톱 팝오버 — 열려 있는 동안만 그린다. 바깥을 누르면 닫는다. */
function ReadingPopover({ onClose, anchor, title, description, children, footer }: PopoverProps) {
  const t = useT(messages);
  const panelRef = useRef<HTMLDivElement>(null);
  const scrollRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const placement = usePlacement(anchor, panelRef, scrollRef, contentRef);
  useFocusTrap(panelRef, true, onClose);

  useEffect(() => {
    function onPointerDown(event: PointerEvent) {
      if (!eventWithin(event, panelRef.current)) { onClose(); }
    }
    document.addEventListener("pointerdown", onPointerDown);
    return () => document.removeEventListener("pointerdown", onPointerDown);
  }, [onClose]);

  return createPortal(
    <div
      ref={panelRef}
      role="dialog"
      aria-modal="false"
      aria-labelledby={titleId}
      tabIndex={-1}
      style={{ top: placement?.top ?? -9999, left: placement?.left ?? -9999, maxHeight: placement?.maxHeight, width: POPOVER_WIDTH }}
      className="absolute z-panel flex flex-col overflow-hidden border border-line bg-canvas-elevated text-fg shadow-overlay outline-none animate-fade-in motion-reduce:animate-none"
    >
      <div className="flex shrink-0 items-start gap-2 px-4 pb-1 pt-3">
        <div className="min-w-0 flex-1">
          <h2 id={titleId} className="text-base font-semibold text-fg">{title}</h2>
          {description ? <p className="mt-1 text-xs text-fg-muted">{description}</p> : null}
        </div>
        <IconButton aria-label={t.close} onClick={onClose} className="-mr-2 -mt-1" icon={<X aria-hidden="true" />} />
      </div>
      <OverlayBody scrollRef={scrollRef} contentRef={contentRef} labelId={titleId}>{children}</OverlayBody>
      {footer ? <div className="flex shrink-0 justify-end gap-2 border-t border-line px-4 py-2">{footer}</div> : null}
    </div>,
    portalRoot(),
  );
}

/** 모바일 — 키트 하단 시트. 키트의 스크롤 잠금은 overflow 만 바꿔서 닫아도 읽던 자리(window.scrollY)가 그대로다. */
function ReadingSheet({ open, onClose, title, description, children, footer, sheetSize }: ReadingOverlayProps) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const titleId = useId();
  return (
    <Sheet open={open} onOpenChange={(next) => { if (!next) { onClose(); } }} title={<span id={titleId}>{title}</span>} description={description} footer={footer}>
      {/* 시트 본문의 좌우 여백(16)만큼 넓혀 스크롤 막대·페이드가 시트 끝까지 닿게 한다 */}
      <div className={cn("-mx-4 flex flex-col", sheetSize === "half" ? "h-[45dvh]" : "max-h-[60dvh]")}>
        <OverlayBody scrollRef={scrollRef} contentRef={contentRef} labelId={titleId}>{children}</OverlayBody>
      </div>
    </Sheet>
  );
}

/**
 * 강의 읽기 중 보조 설명 — 본문을 밀어내거나 스크롤 위치를 바꾸지 않는 오버레이.
 * 데스크톱(md+): 대상 옆에 붙는 팝오버(문서 좌표, 본문과 함께 스크롤). 모바일: 키트 하단 시트.
 * 설명은 열린 뒤에 도착해 커지므로 내용 크기가 바뀔 때마다 자리를 다시 잡는다(한 번만 재면 화면 아래로 잘렸다, 2026-11-10).
 */
export function ReadingOverlay({ open, sheetSize = "fit", ...rest }: ReadingOverlayProps) {
  const desktop = useMediaQuery("(min-width: 768px)");
  if (!desktop) { return <ReadingSheet open={open} sheetSize={sheetSize} {...rest} />; }
  return open ? <ReadingPopover {...rest} /> : null;
}
