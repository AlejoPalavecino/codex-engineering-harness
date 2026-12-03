import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { docsApi, githubApi, projectsApi, taskboardsApi } from "./api";
import "highlight.js/styles/github-dark.css";
import "./App.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App api={projectsApi} docsApi={docsApi} boardsApi={taskboardsApi} githubApi={githubApi} />
  </StrictMode>,
);
