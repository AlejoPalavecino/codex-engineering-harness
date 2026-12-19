import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { architectureApi, docsApi, environmentsApi, githubApi, profileApi, projectsApi, sessionsApi, taskboardsApi, traceApi } from "./api";
import "highlight.js/styles/github-dark.css";
import "./App.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App api={projectsApi} docsApi={docsApi} boardsApi={taskboardsApi} githubApi={githubApi} profileApi={profileApi} traceApi={traceApi} environmentsApi={environmentsApi} architectureApi={architectureApi} sessionsApi={sessionsApi} />
  </StrictMode>,
);
