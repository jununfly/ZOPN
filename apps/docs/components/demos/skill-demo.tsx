"use client";

import { CLIP_MANIFEST } from "./clip-manifest";
import { EditorialClip, useDemoCopy } from "./demo-kit";

const copy = {
  en: {
    title: "Inspect and reuse workspace Skills",
    chapters: ["Workspace skills", "SKILL.md & files", "Mounted agents"],
    caption: "Each skill packages SKILL.md and optional supporting files; mounting it syncs the method to every run automatically.",
  },
  zh: {
    title: "管理并复用工作区 Skills",
    chapters: ["工作区 Skills 列表", "SKILL.md 与文件", "挂载的智能体"],
    caption: "每个 Skill 以 SKILL.md 为核心打包可复用方法；挂载给智能体后，Zopn 会在执行时自动同步到运行时。",
  },
  "zh-Hant": {
    title: "管理並複用工作區 Skills",
    chapters: ["工作區 Skills 列表", "SKILL.md 與檔案", "掛載的智能體"],
    caption: "每個 Skill 以 SKILL.md 打包可複用方法；掛載給智能體後，執行時會自動同步至執行環境。",
  },
};

export function SkillDemo() {
  const t = useDemoCopy(copy);
  const meta = CLIP_MANIFEST.skill ?? { duration: 5.5, chapters: [] };
  const chapters = t.chapters.map((label, i) => ({
    label,
    at: meta.chapters[i]?.at ?? (i * meta.duration) / t.chapters.length,
  }));
  return <EditorialClip slug="skill" title={t.title} chapters={chapters} duration={meta.duration} caption={t.caption} />;
}
