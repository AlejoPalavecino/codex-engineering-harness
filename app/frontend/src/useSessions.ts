import { useCallback, useEffect, useRef, useState } from "react";
import { errorMessage, type SessionsApi, type SessionView } from "./api";

export interface SessionList {
  sessions: SessionView[];
  loading: boolean;
  error: string | null;
  /** Reads the list again; null when it failed or the project changed meanwhile. */
  reload(): Promise<SessionView[] | null>;
}

const none: SessionView[] = [];

/** The sessions of one project, shared by the sidebar and the Sesiones view. */
export function useSessions(api: SessionsApi | undefined, projectId: string | null): SessionList {
  const [state, setState] = useState<{ projectId: string | null; sessions: SessionView[]; error: string | null }>({ projectId: null, sessions: none, error: null });
  const wanted = useRef(projectId);
  wanted.current = projectId;
  // Only the newest answer counts: an older one may arrive later.
  const seq = useRef(0);

  const reload = useCallback(async () => {
    if (!api || !projectId) return null;
    const mine = ++seq.current;
    const current = () => mine === seq.current && wanted.current === projectId;
    try {
      const sessions = await api.list(projectId);
      if (!current()) return null;
      setState({ projectId, sessions, error: null });
      return sessions;
    } catch (err) {
      if (current()) setState((s) => ({ projectId, sessions: s.projectId === projectId ? s.sessions : none, error: errorMessage(err) }));
      return null;
    }
  }, [api, projectId]);

  useEffect(() => {
    if (!api || !projectId) return;
    void reload();
    return api.onExit((ev) => {
      // Shown at once; the list then brings the state of its worktree.
      setState((s) => ({
        ...s,
        sessions: s.sessions.map((it) => (it.id === ev.sessionID ? { ...it, state: it.worktree.exists ? "stopped" : "missing", exitCode: ev.exitCode } : it)),
      }));
      void reload();
    });
  }, [api, projectId, reload]);

  // Sessions of the previous project are never shown under this one.
  const own = state.projectId === projectId;
  return { sessions: own ? state.sessions : none, loading: !!api && !!projectId && !own, error: own ? state.error : null, reload };
}
