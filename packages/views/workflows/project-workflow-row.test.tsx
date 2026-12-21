import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { IssueWorkflow, Project } from "@zopn/core/types";
import { renderWithI18n } from "../test/i18n";
import { ProjectWorkflowControl } from "./project-workflow-row";

const releaseWorkflow = {
  id: "wf-release",
  workspace_id: "workspace-1",
  name: "版本发布",
  description: "",
  is_default: false,
  owner_id: null,
  steps: [],
  project_ids: ["project-1"],
  created_at: "",
  updated_at: "",
} as IssueWorkflow;

vi.mock("@tanstack/react-query", () => ({ useQuery: () => ({ data: [] }) }));
vi.mock("@zopn/core/api", () => ({ api: {}, clientErrorMessage: () => null }));
vi.mock("@zopn/core/hooks", () => ({ useWorkspaceId: () => "workspace-1" }));
vi.mock("@zopn/core/projects/queries", () => ({ projectListOptions: () => ({}) }));
vi.mock("@zopn/core/issue-workflows", () => ({
  useIssueWorkflows: () => ({ workflows: [releaseWorkflow] }),
  resolveProjectWorkflow: () => releaseWorkflow,
  handoffStepCount: () => 3,
  useSetProjectWorkflow: () => ({ isPending: false, mutateAsync: vi.fn() }),
}));
vi.mock("./workflow-mapping-dialog", () => ({ WorkflowMappingDialog: () => null }));

afterEach(cleanup);

const project = { id: "project-1", title: "Zopn 线上发布", workflow_id: "wf-release" } as Project;

describe("ProjectWorkflowControl", () => {
  // ZOPN-8119: in the narrow project sidebar the handoff count used to keep its
  // width and squeeze the workflow name down to a single glyph.
  it("gives the whole row to the workflow name and moves the handoff count to the title", () => {
    renderWithI18n(<ProjectWorkflowControl project={project} onOpen={vi.fn()} />);

    const trigger = screen.getByRole("button", { name: /版本发布/ });
    expect(trigger.getAttribute("title")).toBe("版本发布 · 3 handoff steps");
    expect(trigger.textContent).toBe("版本发布");
  });

  // ZOPN-8941: the row opens the flow panel instead of a second switch list.
  it("opens the flow panel when clicked", () => {
    const onOpen = vi.fn();
    renderWithI18n(<ProjectWorkflowControl project={project} onOpen={onOpen} />);

    fireEvent.click(screen.getByRole("button", { name: /版本发布/ }));

    expect(onOpen).toHaveBeenCalledOnce();
  });
});
