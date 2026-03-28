import { FormEvent, useEffect, useState } from "react";
import {
  activateAdminQuestion,
  closeAdminQuestion,
  createAdminQuestion,
  deleteAdminQuestion,
  fetchAdminQuestions,
  fetchAdminSettings,
  fetchAdminUsers,
  resolveAdminQuestion,
  updateAdminSettings,
  type AdminQuestionCreatePayload,
  type AdminSettings,
  type AdminSettingsPayload,
  type AdminUser,
  type QuestionSummary
} from "../api/client";
import { useAuth } from "../auth/AuthProvider";

const initialQuestionForm: AdminQuestionCreatePayload = {
  slug: "",
  title: "",
  description: "",
  options: ["", ""]
};

export function AdminPage() {
  const { session } = useAuth();
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [questions, setQuestions] = useState<QuestionSummary[]>([]);
  const [settings, setSettings] = useState<AdminSettings | null>(null);
  const [questionForm, setQuestionForm] = useState<AdminQuestionCreatePayload>(initialQuestionForm);
  const [isLoading, setLoading] = useState(true);
  const [isSaving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    if (!session || session.user.role !== "admin") {
      return;
    }

    async function load() {
      try {
        setLoading(true);
        const [loadedUsers, loadedQuestions, loadedSettings] = await Promise.all([
          fetchAdminUsers(session.token),
          fetchAdminQuestions(session.token),
          fetchAdminSettings(session.token)
        ]);
        if (!active) {
          return;
        }
        setUsers(loadedUsers);
        setQuestions(loadedQuestions);
        setSettings(loadedSettings);
        setError(null);
      } catch (loadError) {
        if (!active) {
          return;
        }
        const message = loadError instanceof Error ? loadError.message : "Could not load admin data";
        setError(message);
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    void load();
    return () => {
      active = false;
    };
  }, [session]);

  if (!session) {
    return null;
  }

  async function refreshQuestionsAndSettings() {
    const [loadedQuestions, loadedSettings] = await Promise.all([
      fetchAdminQuestions(session.token),
      fetchAdminSettings(session.token)
    ]);
    setQuestions(loadedQuestions);
    setSettings(loadedSettings);
  }

  async function onCreateQuestion(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError(null);
    setSuccess(null);
    try {
      const payload: AdminQuestionCreatePayload = {
        ...questionForm,
        options: questionForm.options.map((option) => option.trim()).filter(Boolean)
      };
      await createAdminQuestion(session.token, payload);
      await refreshQuestionsAndSettings();
      setQuestionForm(initialQuestionForm);
      setSuccess("Question created.");
    } catch (createError) {
      const message = createError instanceof Error ? createError.message : "Could not create question";
      setError(message);
    } finally {
      setSaving(false);
    }
  }

  async function runQuestionAction(action: () => Promise<void>, message: string) {
    setSaving(true);
    setError(null);
    setSuccess(null);
    try {
      await action();
      await refreshQuestionsAndSettings();
      setSuccess(message);
    } catch (actionError) {
      const messageText = actionError instanceof Error ? actionError.message : "Admin action failed";
      setError(messageText);
    } finally {
      setSaving(false);
    }
  }

  async function onSaveSettings(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!settings) {
      return;
    }
    setSaving(true);
    setError(null);
    setSuccess(null);
    const payload: AdminSettingsPayload = {
      defaultQuestionDurationMinutes: settings.default_question_duration_minutes,
      minBet: settings.min_bet,
      maxBet: settings.max_bet,
      creatorFeePercent: settings.creator_fee_percent,
      dailyAllowance: settings.daily_allowance
    };
    try {
      const updated = await updateAdminSettings(session.token, payload);
      setSettings(updated);
      setSuccess("Settings updated.");
    } catch (saveError) {
      const message = saveError instanceof Error ? saveError.message : "Could not update settings";
      setError(message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className="panel-grid admin-grid">
      <article className="panel card-glass">
        <p className="kicker">Operator Tower</p>
        <h1>Operator Tower</h1>
        <p className="subtle">Manage users, curate the next rounds, and tune the game economy.</p>
        {error && <p className="error-banner">{error}</p>}
        {success && <p className="success-banner">{success}</p>}
      </article>

      <article className="panel card-glass">
        <h2>Users</h2>
        {isLoading && <p className="subtle">Loading users...</p>}
        {!isLoading && (
          <ul className="admin-user-list">
            {users.map((user) => (
              <li key={user.id}>
                <span aria-hidden>{user.avatarEmoji}</span>
                <div>
                  <strong>{user.email}</strong>
                  <p>{user.role}</p>
                </div>
              </li>
            ))}
          </ul>
        )}
      </article>

      <article className="panel card-glass">
        <h2>Create question</h2>
        <form className="form-stack" onSubmit={onCreateQuestion}>
          <label>
            Slug
            <input
              value={questionForm.slug}
              onChange={(event) => setQuestionForm((current) => ({ ...current, slug: event.target.value }))}
              required
            />
          </label>
          <label>
            Title
            <input
              value={questionForm.title}
              onChange={(event) => setQuestionForm((current) => ({ ...current, title: event.target.value }))}
              required
            />
          </label>
          <label>
            Description
            <input
              value={questionForm.description}
              onChange={(event) => setQuestionForm((current) => ({ ...current, description: event.target.value }))}
              required
            />
          </label>
          <label>
            Option A
            <input
              value={questionForm.options[0]}
              onChange={(event) =>
                setQuestionForm((current) => ({ ...current, options: [event.target.value, current.options[1]] }))
              }
              required
            />
          </label>
          <label>
            Option B
            <input
              value={questionForm.options[1]}
              onChange={(event) =>
                setQuestionForm((current) => ({ ...current, options: [current.options[0], event.target.value] }))
              }
              required
            />
          </label>
          <button className="brand-btn" disabled={isSaving} type="submit">
            {isSaving ? "Saving..." : "Create question"}
          </button>
        </form>
      </article>

      <article className="panel card-glass">
        <h2>Question lifecycle</h2>
        {isLoading && <p className="subtle">Loading questions...</p>}
        {!isLoading && (
          <ul className="admin-question-list">
            {questions.map((question) => (
              <li key={question.id}>
                <div>
                  <strong>{question.title}</strong>
                  <p>
                    {question.slug} · {question.status}
                  </p>
                </div>
                <div className="action-row">
                  <button
                    className="ghost-btn"
                    disabled={isSaving || question.status === "active" || question.status === "closed"}
                    onClick={() => runQuestionAction(() => activateAdminQuestion(session.token, question.slug), "Question activated.")}
                    type="button"
                  >
                    Activate
                  </button>
                  <button
                    className="ghost-btn"
                    disabled={isSaving || question.status !== "active"}
                    onClick={() => runQuestionAction(() => closeAdminQuestion(session.token, question.slug), "Question closed.")}
                    type="button"
                  >
                    Close
                  </button>
                  <button
                    className="ghost-btn"
                    disabled={isSaving || question.status !== "closed"}
                    onClick={() => runQuestionAction(() => resolveAdminQuestion(session.token, question.slug), "Question resolved.")}
                    type="button"
                  >
                    Resolve
                  </button>
                  <button
                    className="ghost-btn"
                    disabled={isSaving || question.status === "active"}
                    onClick={() => runQuestionAction(() => deleteAdminQuestion(session.token, question.slug), "Question deleted.")}
                    type="button"
                  >
                    Delete
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </article>

      <article className="panel card-glass">
        <h2>Global settings</h2>
        {!settings && <p className="subtle">Loading settings...</p>}
        {settings && (
          <form className="form-stack" onSubmit={onSaveSettings}>
            <label>
              Default question duration (minutes)
              <input
                type="number"
                value={settings.default_question_duration_minutes}
                onChange={(event) =>
                  setSettings((current) =>
                    current ? { ...current, default_question_duration_minutes: Number(event.target.value) } : current
                  )
                }
                min={1}
                required
              />
            </label>
            <label>
              Min bet
              <input
                type="number"
                value={settings.min_bet}
                onChange={(event) =>
                  setSettings((current) => (current ? { ...current, min_bet: Number(event.target.value) } : current))
                }
                min={0}
                required
              />
            </label>
            <label>
              Max bet
              <input
                type="number"
                value={settings.max_bet}
                onChange={(event) =>
                  setSettings((current) => (current ? { ...current, max_bet: Number(event.target.value) } : current))
                }
                min={0}
                required
              />
            </label>
            <label>
              Creator fee percent
              <input
                type="number"
                value={settings.creator_fee_percent}
                onChange={(event) =>
                  setSettings((current) =>
                    current ? { ...current, creator_fee_percent: Number(event.target.value) } : current
                  )
                }
                min={0}
                max={50}
                required
              />
            </label>
            <label>
              Daily allowance
              <input
                type="number"
                value={settings.daily_allowance}
                onChange={(event) =>
                  setSettings((current) =>
                    current ? { ...current, daily_allowance: Number(event.target.value) } : current
                  )
                }
                min={0}
                required
              />
            </label>
            <button className="brand-btn" disabled={isSaving} type="submit">
              {isSaving ? "Saving..." : "Save settings"}
            </button>
          </form>
        )}
      </article>
    </section>
  );
}
