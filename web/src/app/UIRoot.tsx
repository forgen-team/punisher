import type { ReactNode } from "react";
import { FeedbackProvider, UIProvider } from "@forgen-team/ui";
import { useLocale, useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { uiMessages } from "./i18n";

/**
 * 부품 키트(@forgen-team/ui) 뿌리: 링크는 앱 라우터 Link, 오버레이·토스트는 portalRoot(Witems 앱 모드는 ctx.portal),
 * 셸 안(inShell)이면 h1·← 는 셸이 그린다. useConfirm·useToast 는 FeedbackProvider 아래에서만 쓴다.
 * 키트 문구 언어(locale)는 앱 언어(설정 > 언어)를 따른다 — 없으면 키트가 한국어로 그려 영어 화면에 ⌘K "명령"·"설정" 등이 한국어로 남는다.
 * app/i18n uiMessages 는 그 사전 위에 앱 말투만 덮는다.
 */
export function UIRoot({ inShell = false, portal = null, children }: { inShell?: boolean; portal?: HTMLElement | null; children: ReactNode }) {
  const messages = useT(uiMessages);
  const locale = useLocale();
  return (
    <UIProvider linkAs={Link} inShell={inShell} portalRoot={portal} locale={locale} messages={messages}>
      <FeedbackProvider>{children}</FeedbackProvider>
    </UIProvider>
  );
}
