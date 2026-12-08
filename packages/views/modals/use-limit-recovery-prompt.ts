"use client";

import { useCallback } from "react";
import { useWorkspaceId } from "@zopn/core/hooks";
import {
  useModalStore,
  type LimitRecoveryReason,
} from "@zopn/core/modals";

/** Opens the shared limit-recovery dialog without closing the current surface. */
export function useLimitRecoveryPrompt(
  reason: LimitRecoveryReason,
): () => void {
  const wsId = useWorkspaceId();

  return useCallback(() => {
    useModalStore.getState().showLimitRecovery(wsId, reason);
  }, [reason, wsId]);
}
