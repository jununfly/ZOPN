"use client";

import { Suspense } from "react";
import { DashboardLayout } from "@zopn/views/layout";
import { ZopnIcon } from "@zopn/ui/components/common/zopn-icon";
import { SearchCommand } from "@zopn/views/search";
import { FloatingChat } from "@zopn/views/chat/floating-chat";
import { StarPrompt } from "@zopn/views/star-prompt";
import { WhatsNewDeck } from "@zopn/views/whats-new";
import { WebNotificationBridge } from "@/components/web-notification-bridge";
import { WorkspaceDocumentTitle } from "@/platform/workspace-document-title";

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <>
      {/* useSearchParams requires a Suspense boundary in the app router. Sits
          outside DashboardLayout so the tab is named while the guard is still
          resolving the workspace. */}
      <Suspense fallback={null}>
        <WorkspaceDocumentTitle />
      </Suspense>
      <DashboardLayout
        loadingIndicator={<ZopnIcon mode="think" size={40} />}
        extra={
          <>
            <SearchCommand />
            <WebNotificationBridge />
            <FloatingChat />
            <StarPrompt />
            <WhatsNewDeck />
          </>
        }
      >
        {children}
      </DashboardLayout>
    </>
  );
}
