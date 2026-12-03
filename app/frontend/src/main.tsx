import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { projectsApi } from "./api";
import "./App.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App api={projectsApi} />
  </StrictMode>,
);
