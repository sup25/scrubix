"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  LayoutDashboard,
  ScrollText,
  ShieldAlert,
  Key,
  Settings,
  Zap,
  LogOut,
  FlaskConical,
  X,
  Shield,
  Webhook,
  BookOpen,
} from "lucide-react";
import { useAuth } from "@/lib/AuthContext";

const nav = [
  { label: "Overview", href: "/dashboard", icon: LayoutDashboard },
  { label: "Playground", href: "/dashboard/playground", icon: FlaskConical },
  { label: "Audit Logs", href: "/dashboard/logs", icon: ScrollText },
  { label: "Redactions", href: "/dashboard/redactions", icon: ShieldAlert },
  { label: "Rules", href: "/dashboard/rules", icon: Shield },
  { label: "Webhooks", href: "/dashboard/webhooks", icon: Webhook },
  { label: "API Keys", href: "/dashboard/keys", icon: Key },
  { label: "Settings", href: "/dashboard/settings", icon: Settings },
  { label: "Guide", href: "/dashboard/guide", icon: BookOpen },
];

interface SidebarProps {
  open: boolean;
  onClose: () => void;
}

export default function Sidebar({ open, onClose }: SidebarProps) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, logout } = useAuth();

  const handleLogout = () => {
    logout();
    onClose();
    router.push("/login");
  };

  return (
    <>
      {/* Mobile overlay */}
      {open && (
        <div
          className="fixed inset-0 z-40 bg-black/40 md:hidden"
          onClick={onClose}
        />
      )}

      <aside
        className={`
          fixed left-0 top-0 z-50 flex h-screen bg-white w-60 flex-col border-r bg-card
          transition-transform duration-300
          ${open ? "translate-x-0" : "-translate-x-full"}
          md:translate-x-0
        `}
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b px-6 py-5">
          <div className="flex items-center gap-2">
            <div className="flex h-7 w-7 items-center justify-center rounded-md bg-blue-600">
              <Zap size={15} color="white" fill="white" />
            </div>
            <span className="text-[15px] font-semibold tracking-[-0.3px]">
              Scrubix
            </span>
          </div>

          {/* Close button (mobile only) */}
          <button
            onClick={onClose}
            className="rounded p-1 hover:bg-muted md:hidden"
          >
            <X size={18} />
          </button>
        </div>

        {/* Navigation */}
        <nav className="flex-1 space-y-0.5 p-3">
          {nav.map(({ label, href, icon: Icon }) => {
            const active = pathname === href;

            return (
              <Link
                key={href}
                href={href}
                onClick={onClose}
                className={`flex items-center gap-2.5 rounded-md px-3 py-2 text-sm transition-colors ${
                  active
                    ? "bg-blue-50 font-medium text-blue-600 dark:bg-blue-950 dark:text-blue-400"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground"
                }`}
              >
                <Icon size={16} />
                {label}
              </Link>
            );
          })}
        </nav>

        {/* Footer */}
        <div className="border-t px-4 py-4">
          <div className="mb-3">
            <div className="truncate text-[13px] font-medium">
              {user?.email || "Not logged in"}
            </div>

            <div className="text-xs text-muted-foreground">
              {user?.role ? `${user.role} · ${user.teamName}` : ""}
            </div>
          </div>

          <button
            onClick={handleLogout}
            className="flex w-full items-center gap-2 rounded-md border px-3 py-2 text-[13px] text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
          >
            <LogOut size={14} />
            Log out
          </button>
        </div>
      </aside>
    </>
  );
}
