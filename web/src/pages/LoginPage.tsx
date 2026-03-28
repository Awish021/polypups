import { FormEvent, useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthProvider";

export function LoginPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const { session, login } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setSubmitting] = useState(false);

  if (session) {
    return <Navigate to="/dashboard" replace />;
  }

  const redirectTo = (location.state as { from?: string } | null)?.from || "/dashboard";

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await login(email, password);
      navigate(redirectTo, { replace: true });
    } catch (submitError) {
      const message = submitError instanceof Error ? submitError.message : "Unable to log in";
      setError(message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <section className="auth-shell">
      <article className="auth-card card-glass">
        <p className="kicker">Welcome back</p>
        <h1>Sign in to Polypups</h1>
        <p className="subtle">Place your vote, back your bet, and watch the crowd reveal.</p>

        <form className="form-stack" onSubmit={onSubmit}>
          <label>
            Username or email
            <input type="text" value={email} onChange={(event) => setEmail(event.target.value)} required />
          </label>

          <label>
            Password
            <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} required />
          </label>

          {error && <p className="error-banner">{error}</p>}

          <button className="brand-btn" disabled={isSubmitting} type="submit">
            {isSubmitting ? "Signing in..." : "Sign in"}
          </button>
        </form>

        <p className="subtle">
          New here? <Link to="/signup">Create an account</Link>
        </p>
      </article>
    </section>
  );
}
