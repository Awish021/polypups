import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "../auth/AuthProvider";

export function ShellLayout() {
  const { session, logout } = useAuth();

  if (!session) {
    return null;
  }

  return (
    <div className="shell-root">
      <header className="topbar card-glass">
        <div>
          <p className="kicker">Polypups</p>
          <strong className="title-mark">Play the crowd. Beat the crowd.</strong>
        </div>
        <div className="profile-pill">
          <span aria-hidden>{session.user.avatarEmoji}</span>
          <span>{session.user.email}</span>
          <button className="ghost-btn" onClick={logout} type="button">
            Log out
          </button>
        </div>
      </header>

      <nav className="tab-nav card-glass" aria-label="Primary">
        <NavLink to="/dashboard" className={({ isActive }) => (isActive ? "tab-link active" : "tab-link")}>
          Dashboard
        </NavLink>
        <NavLink to="/leaderboard" className={({ isActive }) => (isActive ? "tab-link active" : "tab-link")}>
          Leaderboard
        </NavLink>
        {session.user.role === "admin" && (
          <NavLink to="/admin" className={({ isActive }) => (isActive ? "tab-link active" : "tab-link")}>
            Admin
          </NavLink>
        )}
      </nav>

      <main className="content-wrap">
        <Outlet />
      </main>
    </div>
  );
}
