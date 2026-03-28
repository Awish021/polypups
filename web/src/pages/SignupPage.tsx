import { FormEvent, useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthProvider";

const AVATARS = ["🐶", "🐺", "🦊", "🦁", "🐼", "🐨", "🦄", "🐯"];

export function SignupPage() {
  const navigate = useNavigate();
  const { session, signup } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [avatarEmoji, setAvatarEmoji] = useState(AVATARS[0]);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setSubmitting] = useState(false);

  if (session) {
    return <Navigate to="/dashboard" replace />;
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await signup(email, password, avatarEmoji);
      navigate("/dashboard", { replace: true });
    } catch (submitError) {
      const message = submitError instanceof Error ? submitError.message : "Unable to sign up";
      setError(message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <section className="auth-shell">
      <article className="auth-card card-glass">
        <p className="kicker">Join the game</p>
        <h1>Set up your player card</h1>
        <p className="subtle">Pick your emoji avatar and step into the market.</p>

        <form className="form-stack" onSubmit={onSubmit}>
          <label>
            Email
            <input type="email" value={email} onChange={(event) => setEmail(event.target.value)} required />
          </label>

          <label>
            Password
            <input
              type="password"
              value={password}
              minLength={8}
              onChange={(event) => setPassword(event.target.value)}
              required
            />
          </label>

          <fieldset>
            <legend>Avatar emoji</legend>
            <div className="avatar-grid">
              {AVATARS.map((avatar) => (
                <button
                  key={avatar}
                  className={avatarEmoji === avatar ? "avatar-chip selected" : "avatar-chip"}
                  onClick={() => setAvatarEmoji(avatar)}
                  type="button"
                >
                  {avatar}
                </button>
              ))}
            </div>
          </fieldset>

          {error && <p className="error-banner">{error}</p>}

          <button className="brand-btn" disabled={isSubmitting} type="submit">
            {isSubmitting ? "Creating account..." : "Create account"}
          </button>
        </form>

        <p className="subtle">
          Already in? <Link to="/login">Sign in</Link>
        </p>
      </article>
    </section>
  );
}
