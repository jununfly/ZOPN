import { resolveDialogLocale, type DialogLocale } from "./dialog-locale";

export interface DaemonErrorCopy {
  updateInProgress: string;
  appQuitting: string;
  cliNotInstalled: string;
  waitingServiceAddress: string;
  recoverySuperseded: string;
  logFileNotFound: string;
  cliNotAvailable: string;
  couldNotStopDaemon: string;
  failedToRestartDaemon: string;
}

const DAEMON_ERROR_COPY: Record<DialogLocale, DaemonErrorCopy> = {
  en: {
    updateInProgress: "An update is being installed. Try again shortly.",
    appQuitting: "Application is quitting.",
    cliNotInstalled: "Zopn CLI is not installed.",
    waitingServiceAddress: "Waiting for the service address.",
    recoverySuperseded: "Daemon recovery was superseded.",
    logFileNotFound: "Log file not found yet.",
    cliNotAvailable: "Zopn CLI is not available.",
    couldNotStopDaemon: "Could not stop the daemon.",
    failedToRestartDaemon: "Failed to restart daemon.",
  },
  "zh-Hans": {
    updateInProgress: "正在安装更新，请稍后再试。",
    appQuitting: "应用正在退出。",
    cliNotInstalled: "尚未安装 Zopn CLI。",
    waitingServiceAddress: "正在等待服务地址。",
    recoverySuperseded: "守护进程恢复已被新操作取代。",
    logFileNotFound: "尚未找到日志文件。",
    cliNotAvailable: "Zopn CLI 当前不可用。",
    couldNotStopDaemon: "无法停止守护进程。",
    failedToRestartDaemon: "无法重启守护进程。",
  },
  "zh-Hant": {
    updateInProgress: "正在安裝更新，請稍後再試。",
    appQuitting: "應用程式正在結束。",
    cliNotInstalled: "尚未安裝 Zopn CLI。",
    waitingServiceAddress: "正在等待服務位址。",
    recoverySuperseded: "守護程序恢復已被新操作取代。",
    logFileNotFound: "尚未找到記錄檔。",
    cliNotAvailable: "Zopn CLI 目前無法使用。",
    couldNotStopDaemon: "無法停止守護程序。",
    failedToRestartDaemon: "無法重新啟動守護程序。",
  },
};

export function getDaemonErrorCopy(preferredLanguage: string): DaemonErrorCopy {
  return DAEMON_ERROR_COPY[resolveDialogLocale(preferredLanguage)];
}
