// Drawn for Chuli on a 20×20 grid: no icon library, no third-party paths.
const shapes = {
  home: "M3 9.5 10 3.5l7 6M5 8.5V16.5h10V8.5M8.5 16.5v-4h3v4",
  boards: "M3 4h4v12H3zM8.5 4h4v7h-4zM14 4h3v9h-3z",
  sessions: "M2.5 4h15v12h-15zM5.5 8l2.5 2-2.5 2M10 12.5h4",
  github: "M5.5 6.5v7M14.5 13.5V9a2.5 2.5 0 0 0-2.5-2.5h-2M11.5 4.5l-2 2 2 2M5.5 2.7a1.9 1.9 0 1 1 0 3.8 1.9 1.9 0 0 1 0-3.8zM5.5 13.5a1.9 1.9 0 1 1 0 3.8 1.9 1.9 0 0 1 0-3.8zM14.5 13.5a1.9 1.9 0 1 1 0 3.8 1.9 1.9 0 0 1 0-3.8z",
  environments: "M3 3.5h14v5H3zM3 11.5h14v5H3zM6 6h.01M6 14h.01M9 6h5M9 14h5",
  docs: "M5 2.5h7l3.5 3.5v11.5H5zM12 2.5V6h3.5M7.5 10h5.5M7.5 13h5.5",
  architecture: "M7.5 3h5v4h-5zM2.5 13h5v4h-5zM12.5 13h5v4h-5zM10 7v3M5 13v-3h10v3",
  trace: "M4.5 4.5h7a3 3 0 0 1 0 6h-4a2.8 2.8 0 0 0 0 5.5h8M13.5 14l2 2-2 2",
  search: "M8.5 3a5.5 5.5 0 1 1 0 11 5.5 5.5 0 0 1 0-11zM12.5 12.5 17 17",
  decisions: "M3 3.5h14v10H9l-4 3.5v-3.5H3zM10 6v3M10 11.2h.01",
  profile: "M10 3a3 3 0 1 1 0 6 3 3 0 0 1 0-6zM4 17c0-3.5 2.5-5.5 6-5.5s6 2 6 5.5",
  project: "M2.5 5h5l1.5 2h8.5v9h-15z",
  blocked: "M10 3 18 16.5H2zM10 8v4M10 14.2h.01",
  sidebar: "M3 3.5h14v13H3zM7.5 3.5v13M13 7.5 10.5 10l2.5 2.5",
  sidebarOpen: "M3 3.5h14v13H3zM7.5 3.5v13M11 7.5l2.5 2.5-2.5 2.5",
  chevron: "M5.5 8l4.5 4.5L14.5 8",
  plus: "M10 4.5v11M4.5 10h11",
  panel: "M3 3.5h14v13H3zM12 3.5v13",
  reduce: "M7.5 3v4.5H3M12.5 3v4.5H17M12.5 17v-4.5H17M7.5 17v-4.5H3",
  expand: "M3 7.5V3h4.5M12.5 3H17v4.5M17 12.5V17h-4.5M7.5 17H3v-4.5",
} as const;

export type IconName = keyof typeof shapes;

export function Icon({ name }: { name: IconName }) {
  return (
    <svg className="icon" viewBox="0 0 20 20" width="18" height="18" aria-hidden="true" focusable="false">
      <path d={shapes[name]} fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
