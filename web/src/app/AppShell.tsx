import { useEffect } from "react";
import { Outlet } from "react-router-dom";
import { AppFrame } from "@forgen-team/ui";
import { useTrackInAppNavigation } from "@/src/shared/lib/in-app-history";
import { useOnline } from "@/src/shared/lib/useOnline";
import { useSectionTabs } from "@/src/widgets/punisher/nav";
import { PunisherLogo } from "@/src/shared/ui/brand";
import { LocaleSync } from "@/src/entities/punisher";
import { useT } from "@/src/shared/i18n";
import { AppPage, useFrameActions, useFrameTitle } from "./AppPage";
import { useAppCommands } from "./commands";
import { messages } from "./i18n";
import { PageActions } from "./PageActions";

/** 문서 제목: "화면 제목 · punisher". */
function useDocumentTitle() {
  const t = useT(messages);
  const title = useFrameTitle();
  useEffect(() => {
    document.title = `${title} · ${t.appName}`;
  }, [t.appName, title]);
}

/**
 * 단독판 앱 틀(policy/20 §2 단독판 열) = ui AppFrame: 상단 바(브랜드 · ⌘K 명령) → 섹션 탭 줄 [오늘·지도·기록] → 본문.
 * 본문은 Page(← · 제목 · 페이지 동작 · Claude 배너). 설정은 페이지 동작 "punisher 설정"으로만 들어간다.
 * ⌘K 는 셸과 같은 명령 목록(app/commands)의 명령 팔레트. 틀은 창 전체(바깥 여백 안쪽, policy/20 §7 개정 4) — 상단 바·탭 줄은 전체 폭,
 * 본문 Page 는 화면마다 같은 시작선(왼쪽)에 붙고 폭은 화면 종류(app/frame)가 정한다. 오늘 1440 은 TodayColumns 가 지킨다.
 * LocaleSync 가 학습 설정의 언어를 화면 언어로 맞춘다.
 */
export function AppShell() {
  const t = useT(messages);
  useDocumentTitle();
  useTrackInAppNavigation();
  const actions = useFrameActions();
  const commands = useAppCommands();
  const tabs = useSectionTabs();
  const online = useOnline();

  return (
    <div onClickCapture={tabs.onClickCapture}>
      <LocaleSync />
      <AppFrame
        brand={{ name: t.appName, href: "/", logo: <PunisherLogo size={20} /> }}
        sections={tabs.sections}
        current={tabs.current}
        sectionsLabel={tabs.label}
        commands={commands}
      >
        <div className="flex flex-1 flex-col gap-4">
          {/* 오프라인 읽기(sw.js): 저장해 둔 화면만 읽을 수 있고 채점·저장은 연결된 뒤에 */}
          {online ? null : <p role="status" className="border border-line bg-warning-subtle px-3 py-2 text-sm text-warning">{t.offline}</p>}
          <AppPage actions={actions.length > 0 ? <PageActions actions={actions} /> : undefined}>
            <Outlet />
          </AppPage>
        </div>
      </AppFrame>
    </div>
  );
}
