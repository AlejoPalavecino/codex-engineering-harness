import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeRaw from "rehype-raw";
import rehypeSanitize from "rehype-sanitize";
import rehypeHighlight from "rehype-highlight";
import type { Element, Node, Root, Text } from "hast";
import { ExpandDiagram } from "./DiagramViewer";

export type MermaidRenderer = (id: string, code: string) => Promise<{ svg: string }>;

let mermaidReady: Promise<typeof import("mermaid").default> | null = null;

/** Renders with the real Mermaid library, loaded on first use, strict mode. */
export const defaultMermaidRenderer: MermaidRenderer = async (id, code) => {
  mermaidReady ??= import("mermaid").then(({ default: mermaid }) => {
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      theme: "base",
      themeVariables: {
        darkMode: true,
        background: "#0c110d",
        fontFamily: '"Cascadia Mono", "Cascadia Code", Consolas, ui-monospace, monospace',
        primaryColor: "#18211a",
        primaryTextColor: "#e6eee4",
        primaryBorderColor: "#5fe07c",
        secondaryColor: "#1f2a21",
        tertiaryColor: "#121913",
        lineColor: "#9aab98",
        textColor: "#e6eee4",
        noteBkgColor: "#2b2618",
        noteTextColor: "#e9d8b4",
        noteBorderColor: "#e9d8b4",
      },
    });
    return mermaid;
  });
  const mermaid = await mermaidReady;
  return mermaid.render(id, code);
};

/** Loads a local image referenced by the document as a data: URL. */
export type ImageLoader = (src: string) => Promise<string>;

interface Props {
  body: string;
  docPath: string;
  onNavigate(path: string): void;
  onOpenExternal(url: string): void;
  renderMermaid?: MermaidRenderer;
  loadImage?: ImageLoader;
  /** Names the enlarged diagrams; the document path by default. */
  diagramTitle?: string;
}

const CALLOUTS: Record<string, string> = {
  note: "Nota",
  tip: "Consejo",
  important: "Importante",
  warning: "Advertencia",
  caution: "Precaución",
};

/**
 * Turns GitHub alerts ("> [!WARNING]") into titled callouts. Runs after
 * sanitizing, so the classes it adds are the app's own.
 */
export function rehypeCallouts() {
  return (tree: Root) => {
    const visit = (node: Root | Element) => {
      for (const child of node.children) {
        if (child.type !== "element") continue;
        if (child.tagName === "blockquote") markCallout(child);
        visit(child);
      }
    };
    visit(tree);
  };
}

function markCallout(quote: Element) {
  const first = quote.children.find((c): c is Element => c.type === "element");
  const text = first?.tagName === "p" ? first.children[0] : undefined;
  if (!first || text?.type !== "text") return;
  const m = /^\s*\[!(\w+)\][ \t]*\n?/.exec(text.value);
  const kind = m?.[1].toLowerCase();
  if (!m || !kind || !Object.hasOwn(CALLOUTS, kind)) return;
  text.value = text.value.slice(m[0].length);
  if (text.value === "") first.children.shift();
  if (first.children[0]?.type === "element" && (first.children[0] as Element).tagName === "br") first.children.shift();
  if (first.children.length === 0) quote.children.splice(quote.children.indexOf(first), 1);
  quote.properties = { ...quote.properties, className: ["callout", `callout-${kind}`] };
  quote.children.unshift({
    type: "element",
    tagName: "p",
    properties: { className: ["callout-title"] },
    children: [{ type: "text", value: CALLOUTS[kind] }],
  });
}

function codeLanguage(node: Element | undefined): string | null {
  const code = node?.children?.[0] as Element | undefined;
  const cls = code?.properties?.className;
  if (!Array.isArray(cls)) return null;
  const lang = cls.map(String).find((c) => c.startsWith("language-"));
  return lang ? lang.slice("language-".length) : null;
}

function CodeBlock({ code, language, children }: { code: string; language: string | null; children: ReactNode }) {
  const [status, setStatus] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const copy = async () => {
    clearTimeout(timer.current);
    try {
      if (!navigator.clipboard) throw new Error("sin portapapeles");
      await navigator.clipboard.writeText(code);
      setStatus("Copiado");
    } catch {
      setStatus("No se pudo copiar");
    }
    timer.current = setTimeout(() => setStatus(""), 2500);
  };
  return (
    <div className="code-block">
      <div className="code-head">
        <span className="code-lang">{language ?? "texto"}</span>
        <span role="status" className="code-status">
          {status}
        </span>
        <button type="button" className="code-copy" onClick={copy} aria-label={`Copiar código${language ? ` ${language}` : ""}`}>
          Copiar
        </button>
      </div>
      <pre>{children}</pre>
    </div>
  );
}

const IMAGE_ERRORS: [RegExp, string][] = [
  [/sale de la carpeta|enlace/i, "está fuera del proyecto"],
  [/tamaño máximo/i, "supera los 8 MB"],
  [/solo se muestran/i, "no es un formato de imagen admitido"],
];

function imageProblem(err: unknown): string {
  const msg = err instanceof Error ? err.message : String(err);
  for (const [re, text] of IMAGE_ERRORS) if (re.test(msg)) return text;
  return /no se pudo abrir/i.test(msg) ? "no se encontró el archivo" : msg;
}

function LocalImage({ src, alt, title, width, load }: { src: string; alt: string; title?: string; width?: string; load?: ImageLoader }) {
  const remote = /^(https?:)?\/\//i.test(src);
  const [state, setState] = useState<{ url?: string; problem?: string }>({});
  useEffect(() => {
    let cancelled = false;
    setState({});
    if (remote) {
      setState({ problem: "es una imagen remota: la app no la descarga" });
    } else if (!load) {
      setState({ problem: "no se puede leer en esta vista" });
    } else {
      load(src)
        .then((url) => !cancelled && setState({ url }))
        .catch((err: unknown) => !cancelled && setState({ problem: imageProblem(err) }));
    }
    return () => {
      cancelled = true;
    };
  }, [src, load, remote]);

  if (state.url) {
    const w = width && /^\d+$/.test(width) ? `${width}px` : undefined;
    return <img src={state.url} alt={alt} title={title} style={w ? { width: w } : undefined} />;
  }
  if (!state.problem) return <span className="image-card loading">Cargando imagen…</span>;
  return (
    <span className="image-card" role="img" aria-label={`Imagen no disponible: ${alt || src}`}>
      <span className="image-alt">{alt || "Imagen sin descripción"}</span>
      <span className="image-why">
        <code>{src}</code> {state.problem}
      </span>
    </span>
  );
}

/**
 * Resolves a link found in docPath to a project-relative .md path, or null
 * when it is not a markdown document inside the project.
 */
export function resolveDocLink(docPath: string, href: string): string | null {
  const target = href.split("#")[0].split("?")[0];
  if (!target || target.startsWith("/") || /^[a-z][a-z0-9+.-]*:/i.test(target)) return null;
  if (!/\.md$/i.test(target)) return null;
  let decoded: string;
  try {
    decoded = decodeURIComponent(target);
  } catch {
    return null; // malformed percent-encoding in untrusted content
  }
  const parts = docPath.split("/").slice(0, -1);
  for (const seg of decoded.split("/")) {
    if (seg === "" || seg === ".") continue;
    if (seg === "..") {
      if (parts.length === 0) return null;
      parts.pop();
    } else {
      parts.push(seg);
    }
  }
  return parts.join("/");
}

function hastText(node: Node | undefined): string {
  if (!node) return "";
  if (node.type === "text") return (node as Text).value;
  const children = (node as Element).children ?? [];
  return children.map((c) => hastText(c as Node)).join("");
}

function isMermaidPre(node: Element | undefined): boolean {
  const code = node?.children?.[0] as Element | undefined;
  const cls = code?.properties?.className;
  return Array.isArray(cls) && cls.includes("language-mermaid");
}

function MermaidBlock({ code, render, title }: { code: string; render: MermaidRenderer; title: string }) {
  const reactId = useId();
  const id = `mmd-${reactId.replace(/[^a-zA-Z0-9]/g, "")}`;
  const [svg, setSvg] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setSvg(null);
    setError(null);
    render(id, code)
      .then((r) => !cancelled && setSvg(r.svg))
      .catch((err: unknown) => {
        if (cancelled) return;
        setError(err instanceof Error ? err.message : String(err));
        // Mermaid leaves an error container in the body on failure.
        document.getElementById(`d${id}`)?.remove();
      });
    return () => {
      cancelled = true;
    };
  }, [code, id, render]);

  if (error) {
    return (
      <div role="alert" className="diagram-error">
        <strong>No se pudo dibujar el diagrama.</strong>
        <pre>{error}</pre>
      </div>
    );
  }
  if (!svg) return <div className="diagram loading">Dibujando diagrama…</div>;
  // Mermaid sanitizes its own SVG output in securityLevel "strict".
  return (
    <figure className="diagram">
      <ExpandDiagram title={title} content={{ svg }} />
      <div dangerouslySetInnerHTML={{ __html: svg }} />
    </figure>
  );
}

export function Markdown({ body, docPath, onNavigate, onOpenExternal, renderMermaid = defaultMermaidRenderer, loadImage, diagramTitle }: Props) {
  const components: Components = {
    pre({ node, children }) {
      if (isMermaidPre(node)) {
        return <MermaidBlock code={hastText(node).replace(/\n$/, "")} render={renderMermaid} title={diagramTitle ?? `Diagrama de ${docPath}`} />;
      }
      return (
        <CodeBlock code={hastText(node).replace(/\n$/, "")} language={codeLanguage(node)}>
          {children}
        </CodeBlock>
      );
    },
    img({ src, alt, title, width }) {
      return <LocalImage src={typeof src === "string" ? src : ""} alt={alt ?? ""} title={title} width={width === undefined ? undefined : String(width)} load={loadImage} />;
    },
    a({ href = "", children }) {
      const external = /^https?:\/\//i.test(href);
      const internal = external ? null : resolveDocLink(docPath, href);
      const onClick = (e: React.MouseEvent) => {
        if (href.startsWith("#")) return;
        e.preventDefault();
        if (external) onOpenExternal(href);
        else if (internal) onNavigate(internal);
      };
      return (
        <a href={href} onClick={onClick} onAuxClick={(e) => e.preventDefault()} title={external ? `${href} (se abre en el navegador)` : undefined}>
          {children as ReactNode}
        </a>
      );
    },
  };

  return (
    <div className="markdown">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[rehypeRaw, rehypeSanitize, rehypeCallouts, [rehypeHighlight, { plainText: ["mermaid"], detect: false }]]}
        components={components}
      >
        {body}
      </ReactMarkdown>
    </div>
  );
}
