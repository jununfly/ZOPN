"use client";

import { CLIP_MANIFEST } from "./clip-manifest";
import { EditorialClip, useDemoCopy } from "./demo-kit";

const copy = {
  en: {
    title: "Chat 1:1 with an agent",
    chapters: ["Send prompt", "Agent runs", "Structured reply"],
    caption: "Each chat message triggers a private run against the agent's local runtime without creating an issue.",
  },
  zh: {
    title: "与智能体一对一对话",
    chapters: ["发送提问", "实时执行", "返回结构化答复"],
    caption: "每条对话消息都会在智能体绑定的本地运行时上触发一次私有运行，无需为此新建任务。",
  },
  "zh-Hant": {
    title: "與智能體一對一對話",
    chapters: ["發送提問", "即時執行", "返回結構化回覆"],
    caption: "每條對話訊息都會在綁定的本機執行環境觸發一次私人執行，無需建立任務。",
  },
};

export function ChatDemo() {
  const t = useDemoCopy(copy);
  const meta = CLIP_MANIFEST.chat ?? { duration: 6.5, chapters: [] };
  const chapters = t.chapters.map((label, i) => ({
    label,
    at: meta.chapters[i]?.at ?? (i * meta.duration) / t.chapters.length,
  }));
  return <EditorialClip slug="chat" title={t.title} chapters={chapters} duration={meta.duration} caption={t.caption} />;
}
