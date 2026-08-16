import { NextRequest, NextResponse } from "next/server";

const AUTH_COOKIE = "scrubix_token";

// Runs at the edge before the dashboard route tree ever renders. The cookie
// is httpOnly (client JS can't read it), but Proxy runs server-side and can
// read it straight off the request — so an unauthenticated user is
// redirected before any page mounts, instead of flashing the dashboard and
// bouncing back client-side.
export function proxy(request: NextRequest) {
  const hasSession = request.cookies.has(AUTH_COOKIE);

  if (!hasSession) {
    const loginUrl = new URL("/login", request.url);
    return NextResponse.redirect(loginUrl);
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/dashboard/:path*"],
};
