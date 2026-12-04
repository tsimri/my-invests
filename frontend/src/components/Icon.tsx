// Small stroke icons drawn inline so the app needs no icon library.
const paths = {
  buy: ["M12 8v8", "M8 12h8", "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18"],
  sell: ["M8 12h8", "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18"],
  history: ["M3 12a9 9 0 1 0 3-6.7", "M3 4v5h5", "M12 7v5l3 2"],
  deposit: ["M12 3v12", "M7 10l5 5l5-5", "M4 20h16"],
  withdrawal: ["M12 15V3", "M7 8l5-5l5 5", "M4 20h16"],
  edit: ["M4 20h4L19 9l-4-4L4 16z", "M13.5 6.5l4 4"],
  delete: ["M4 7h16", "M10 11v6", "M14 11v6", "M6 7l1 13h10l1-13", "M9 7V4h6v3"],
} as const;

export type IconName = keyof typeof paths;

export function Icon({ name }: { name: IconName }) {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {paths[name].map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

type IconButtonProps = {
  icon: IconName;
  label: string;
  tone?: "positive" | "negative" | "danger" | "accent";
  onClick: () => void;
  onBlur?: () => void;
};

export function IconButton({ icon, label, tone, onClick, onBlur }: IconButtonProps) {
  return (
    <button
      type="button"
      className={tone ? `icon-action ${tone}` : "icon-action"}
      title={label}
      aria-label={label}
      onClick={onClick}
      onBlur={onBlur}
    >
      <Icon name={icon} />
    </button>
  );
}
