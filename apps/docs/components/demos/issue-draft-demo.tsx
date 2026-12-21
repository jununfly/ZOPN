"use client";

import { CLIP_MANIFEST } from "./clip-manifest";
import { EditorialClip, useDemoCopy } from "./demo-kit";

const copy = {
  en: {
    title: "Create an issue with an agent (C)",
    chapters: ["Press C", "Describe the goal", "Create & start"],
    caption: "Press C from anywhere in the workspace, write a plain-language goal, and let Zopn draft and start the issue.",
  },
  zh: {
    title: "按 C 快速通过智能体创建任务",
    chapters: ["按 C 打开弹窗", "用自然语言描述目标", "创建并启动"],
    caption: "在工作区任意位置按 C 呼出新建任务窗，直接描述目标即可自动生成结构化任务并交给智能体处理。",
  },
  "zh-Hant": {
    title: "按 C 透過智能體快速建立任務",
    chapters: ["按 C 開啟視窗", "以自然語言描述目標", "建立並啟動"],
    caption: "在工作區任一位置按 C 呼出新建任務視窗，輸入目標即可自動建立並交給智能體執行。",
  },
};

export function IssueDraftDemo() {
  const t = useDemoCopy(copy);
  const meta = CLIP_MANIFEST["issue-draft"] ?? { duration: 5.5, chapters: [] };
  const chapters = t.chapters.map((label, i) => ({
    label,
    at: meta.chapters[i]?.at ?? (i * meta.duration) / t.chapters.length,
  }));
  return <EditorialClip slug="issue-draft" title={t.title} chapters={chapters} duration={meta.duration} caption={t.caption} />;
}
