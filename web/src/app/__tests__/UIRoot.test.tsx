import { act, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Provider as JotaiProvider, createStore } from "jotai";
import { MemoryRouter } from "react-router-dom";
import { AppFrame, useUI, useUiLocale } from "@forgen-team/ui";
import { localeAtom, type Locale } from "@/src/shared/i18n";
import { UIRoot } from "../UIRoot";

/** 키트 문구가 앱 언어를 따르는지 — 지금 언어와 합쳐진 문구 몇 개를 글로 내보인다. */
function Probe() {
  const { messages } = useUI();
  const { locale } = useUiLocale();
  return <p data-testid="probe">{[locale, messages.commands, messages.settings, messages.retry].join("|")}</p>;
}

function renderRoot(locale: Locale, inShell: boolean) {
  const store = createStore();
  store.set(localeAtom, locale);
  const view = render(
    <JotaiProvider store={store}>
      <MemoryRouter>
        <UIRoot inShell={inShell}>
          <Probe />
          {inShell ? null : (
            <AppFrame brand={{ name: "punisher", href: "/" }} commands={[{ id: "x", label: "X", onSelect: () => undefined }]}>
              <div />
            </AppFrame>
          )}
        </UIRoot>
      </MemoryRouter>
    </JotaiProvider>,
  );
  return { store, view };
}

describe("UIRoot — kit strings follow the app language", () => {
  it("standalone in English: kit dictionary is English (⌘K button, settings), app overrides stay", () => {
    renderRoot("en", false);
    expect(screen.getByTestId("probe")).toHaveTextContent("en|Commands|Settings|Try again");
    expect(screen.getByRole("button", { name: /^Commands/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^명령/ })).toBeNull();
  });

  it("standalone in Korean keeps the Korean kit strings", () => {
    renderRoot("ko", false);
    expect(screen.getByTestId("probe")).toHaveTextContent("ko|명령|설정|다시 시도");
    expect(screen.getByRole("button", { name: /^명령/ })).toBeInTheDocument();
  });

  it("inside the Witems shell too, and it follows a language change without remounting", () => {
    const { store } = renderRoot("en", true);
    expect(screen.getByTestId("probe")).toHaveTextContent("en|Commands|Settings|Try again");
    act(() => { store.set(localeAtom, "ko"); });
    expect(screen.getByTestId("probe")).toHaveTextContent("ko|명령|설정|다시 시도");
  });
});
