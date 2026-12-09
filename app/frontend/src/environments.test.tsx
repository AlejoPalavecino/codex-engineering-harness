import { describe, expect, it } from "vitest";
import { normalizeEnvironments, normalizeLevels, type EnvironmentsView, type ProjectLevels } from "./api";

// Go sends empty slices as null and omits empty optional fields; the views
// always get arrays.
describe("normalización de Entornos", () => {
  it("convierte en listas los null del pipeline", () => {
    const raw = {
      file: { path: ".chuli/environments.json", found: true, stages: null, problems: null },
      pipeline: {
        stages: null,
        pullRequests: [{ number: 3, title: "t", url: "u", mergedAt: "", mergeCommit: "", base: "develop", stages: null, current: "dev", named: null, gates: [{ kind: "ci", source: "github", status: "met", details: null }] }],
        gaps: null,
        problems: null,
        drift: null,
      },
      repo: "acme/demo",
      read: 1,
      limit: 200,
      linked: null,
      tasks: null,
      problem: undefined,
    } as unknown as EnvironmentsView;
    const v = normalizeEnvironments(raw);
    expect(v.file.stages).toEqual([]);
    expect(v.file.problems).toEqual([]);
    expect(v.pipeline?.stages).toEqual([]);
    expect(v.pipeline?.gaps).toEqual([]);
    expect(v.pipeline?.drift).toEqual([]);
    expect(v.pipeline?.pullRequests[0].gates[0].details).toEqual([]);
    expect(v.pipeline?.pullRequests[0].named).toEqual([]);
    expect(v.linked).toEqual({});
    expect(v.tasks).toEqual([]);
    expect(v.problem).toBeNull();
    expect(normalizeEnvironments({ ...raw, pipeline: null }).pipeline).toBeNull();
  });

  it("convierte en listas los null de los niveles", () => {
    const l = normalizeLevels({ level: 0, atLeast: false, steps: null, next: { from: 0, to: 1, gain: "g", files: null, notes: null } } as unknown as ProjectLevels);
    expect(l.steps).toEqual([]);
    expect(l.next?.files).toEqual([]);
    expect(l.next?.notes).toEqual([]);
    expect(normalizeLevels({ level: 3, atLeast: false, steps: [], next: null }).next).toBeNull();
  });
});
