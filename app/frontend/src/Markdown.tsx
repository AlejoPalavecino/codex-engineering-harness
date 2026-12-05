import { useEffect, useId, useState, type ReactNode } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeRaw from "rehype-raw";
import rehypeSanitize from "rehype-sanitize";
import rehypeHighlight from "rehype-highlight";
import type { Element, Node, Text } from "hast";

export type MermaidRenderer = (id: string, code: string) => Promise<{ svg: string }>;

let mermaidReady: Promise<typeof import("mermaid").default> | null = null;

/** Renders with the real Mermaid library, loaded on first use, strict mode. */
export const defaultMermaidRenderer: MermaidRenderer = async (id, code) => {
  mermaidReady ??= import("mermaid").then(({ default: mermaid }) => {
    mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: "dark" });
    return mermaid;
  });
  const mermaid = await mermaidReady;
  return mermaid.render(id, code);
};

interface Props {
  body: string;
  docPath: string;
  onNavigate(path: string): void;
  onOpenExternal(url: string): void;
  renderMermaid?: MermaidRenderer;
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

function MermaidBlock({ code, render }: { code: string; render: MermaidRenderer }) {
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
  return <div className="diagram" dangerouslySetInnerHTML={{ __html: svg }} />;
}

export function Markdown({ body, docPath, onNavigate, onOpenExternal, renderMermaid = defaultMermaidRenderer }: Props) {
  const components: Components = {
    pre({ node, children }) {
      if (isMermaidPre(node)) {
        return <MermaidBlock code={hastText(node).replace(/\n$/, "")} render={renderMermaid} />;
      }
      return <pre>{children}</pre>;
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
        rehypePlugins={[rehypeRaw, rehypeSanitize, [rehypeHighlight, { plainText: ["mermaid"], detect: false }]]}
        components={components}
      >
        {body}
      </ReactMarkdown>
    </div>
  );
}
