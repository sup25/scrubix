export default function StatCard({
  label,
  value,
  icon: Icon,
  iconClass,
  iconBgClass,
  sub,
}: {
  label: string;
  value: string;
  icon: React.ElementType;
  iconClass: string;
  iconBgClass: string;
  sub?: string;
}) {
  return (
    <div className="flex flex-col gap-2 rounded-xl border bg-card px-4 py-4 sm:px-6 sm:py-5">
      <div className="flex items-start justify-between">
        <span className="text-xs text-muted-foreground sm:text-sm">
          {label}
        </span>
        <div
          className={`flex h-7 w-7 items-center justify-center rounded-lg sm:h-8 sm:w-8 ${iconBgClass}`}
        >
          <Icon size={14} className={iconClass} />
        </div>
      </div>
      <div>
        <div className="text-lg font-semibold tracking-tight sm:text-2xl lg:text-3xl">
          {value}
        </div>
        {sub && <div className="mt-1 text-xs text-muted-foreground">{sub}</div>}
      </div>
    </div>
  );
}
