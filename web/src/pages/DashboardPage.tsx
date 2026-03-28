import { FormEvent, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  buildShareQuestionUrl,
  fetchActiveFeed,
  listUserBadges,
  fetchLeaderboard,
  submitParticipation,
  awardUserBadges,
  type ActiveFeedResponse,
  type BadgeAward,
  type LeaderboardEntry,
  type ParticipationPayload
} from "../api/client";
import { useAuth } from "../auth/AuthProvider";

const BADGE_META: Record<string, { title: string; icon: string; description: string }> = {
  "the-sniper": { title: "The Sniper", icon: "🎯", description: "3 snipes in a row or 75% over last 6" },
  "big-spender": { title: "Big Spender", icon: "💸", description: "Hit the max bet slider" },
  "lone-wolf": { title: "Lone Wolf", icon: "🐺", description: "Win when fewer than 20% guessed right" },
  "the-instigator": { title: "The Instigator", icon: "🧨", description: "Create a divisive winning round" },
  "the-prophet": { title: "The Prophet", icon: "🔮", description: "Vote and bet both on the winner" },
  "captain-obvious": { title: "Captain Obvious", icon: "🧭", description: "Create a 90% consensus round" },
  "the-philanthropist": { title: "The Philanthropist", icon: "🤝", description: "Rebounded by daily allowance" }
};

function timeUntil(closesAt?: string): string {
  if (!closesAt) {
    return "Open until the admin closes it";
  }
  const msLeft = new Date(closesAt).getTime() - Date.now();
  if (msLeft <= 0) {
    return "Closing now";
  }
  const totalMinutes = Math.floor(msLeft / 60000);
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  if (hours <= 0) {
    return `${minutes}m left`;
  }
  return `${hours}h ${minutes}m left`;
}

export function DashboardPage() {
  const { session } = useAuth();
  const [feed, setFeed] = useState<ActiveFeedResponse | null>(null);
  const [friends, setFriends] = useState<LeaderboardEntry[]>([]);
  const [badges, setBadges] = useState<BadgeAward[]>([]);
  const [isLoading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [voteOptionId, setVoteOptionId] = useState<number | null>(null);
  const [betOptionId, setBetOptionId] = useState<number | null>(null);
  const [betAmount, setBetAmount] = useState(0);
  const [snipeTargetUserId, setSnipeTargetUserId] = useState<number | null>(null);
  const [snipeOptionId, setSnipeOptionId] = useState<number | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitSuccess, setSubmitSuccess] = useState<string | null>(null);
  const [isSubmitting, setSubmitting] = useState(false);

  useEffect(() => {
    let active = true;
    if (!session) {
      return;
    }

    async function load() {
      try {
        setLoading(true);
        await awardUserBadges(session.token, session.user.id).catch(() => undefined);
        const [nextFeed, leaderboard, nextBadges] = await Promise.all([
          fetchActiveFeed(session.token),
          fetchLeaderboard(session.token),
          listUserBadges(session.token, session.user.id)
        ]);
        if (!active) {
          return;
        }
        setFeed(nextFeed);
        setError(null);
        setBetAmount(nextFeed.question ? nextFeed.limits.minBet : 0);
        setVoteOptionId(null);
        setBetOptionId(null);
        setSnipeTargetUserId(null);
        setSnipeOptionId(null);
        setSubmitError(null);
        setSubmitSuccess(null);
        setFriends((Array.isArray(leaderboard) ? leaderboard : []).filter((entry) => entry.id !== session.user.id));
        setBadges(Array.isArray(nextBadges) ? nextBadges : []);
      } catch (loadError) {
        if (!active) {
          return;
        }
        const message = loadError instanceof Error ? loadError.message : "Could not load active question";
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

  const canSubmit = useMemo(() => {
    if (!feed?.question || !voteOptionId || !betOptionId) {
      return false;
    }
    if (snipeTargetUserId && !snipeOptionId) {
      return false;
    }
    return true;
  }, [betOptionId, feed, snipeOptionId, snipeTargetUserId, voteOptionId]);

  if (!session) {
    return null;
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!feed?.question || !voteOptionId || !betOptionId) {
      return;
    }

    const payload: ParticipationPayload = {
      voteOptionId,
      betOptionId,
      betAmount
    };
    if (snipeTargetUserId && snipeOptionId) {
      payload.snipeTargetUserId = snipeTargetUserId;
      payload.snipeOptionId = snipeOptionId;
    }

    setSubmitting(true);
    setSubmitError(null);
    setSubmitSuccess(null);
    try {
      await submitParticipation(session.token, feed.question.slug, payload);
      setSubmitSuccess("Move locked. Results stay hidden until reveal.");
    } catch (submitParticipationError) {
      const message = submitParticipationError instanceof Error ? submitParticipationError.message : "Could not submit move";
      setSubmitError(message);
    } finally {
      setSubmitting(false);
    }
  }

  const shareUrl = feed?.question ? buildShareQuestionUrl(feed.question.slug) : "";
  const whatsappHref = feed?.question
    ? `https://wa.me/?text=${encodeURIComponent(`${feed.question.title} ${shareUrl}`)}`
    : "#";

  return (
    <section className="panel-grid dashboard-grid">
      <article className="panel card-glass spotlight-panel">
        <p className="kicker">Daily Pulse</p>
        <h1>Daily Pulse</h1>
        <p className="subtle">
          One live question at a time. Vote honestly, bet on the crowd, and keep your read private until reveal.
        </p>
        <div className="profile-strip">
          <span className="avatar-bubble" aria-hidden>
            {session.user.avatarEmoji}
          </span>
          <div>
            <strong>{session.user.email}</strong>
            <p className="subtle">Blind round active: no vote counts or pools are visible before close.</p>
          </div>
        </div>
        <div>
          <p className="kicker">Active badges</p>
          <div className="badge-row">
            {Object.entries(BADGE_META).map(([badgeID, badge]) => {
              const unlocked = badges.some((entry) => entry.badge_id === badgeID);
              return (
                <article key={badgeID} className={unlocked ? "badge-pill unlocked" : "badge-pill"}>
                  <span aria-hidden>{badge.icon}</span>
                  <div>
                    <strong>{badge.title}</strong>
                    <p>{unlocked ? badge.description : "Locked"}</p>
                  </div>
                </article>
              );
            })}
          </div>
        </div>
      </article>

      <article className="panel card-glass gameplay-panel">
        <p className="kicker">Active Question</p>
        {isLoading && <p className="subtle">Loading active question...</p>}
        {error && <p className="error-banner">{error}</p>}

        {!isLoading && !error && !feed?.question && (
          <div className="empty-state">
            <h2>No active question right now</h2>
            <p className="subtle">An admin will activate the next round soon.</p>
          </div>
        )}

        {!isLoading && !error && feed?.question && (
          <form className="form-stack game-form" onSubmit={onSubmit}>
            <h2>{feed.question.title}</h2>
            <p className="subtle">{feed.question.description}</p>
            <p className="timer-chip">{timeUntil(feed.question.closesAt)}</p>

            <fieldset>
              <legend>1. Your honest vote</legend>
              <div className="choice-grid">
                {feed.options.map((option) => (
                  <label key={`vote-${option.id}`} className={voteOptionId === option.id ? "choice-chip selected" : "choice-chip"}>
                    <input
                      type="radio"
                      name="voteOption"
                      value={option.id}
                      checked={voteOptionId === option.id}
                      onChange={() => setVoteOptionId(option.id)}
                    />
                    <span>{option.label}</span>
                  </label>
                ))}
              </div>
            </fieldset>

            <fieldset>
              <legend>2. Bet on the crowd's most popular answer</legend>
              <div className="choice-grid">
                {feed.options.map((option) => (
                  <label key={`bet-${option.id}`} className={betOptionId === option.id ? "choice-chip selected" : "choice-chip"}>
                    <input
                      type="radio"
                      name="betOption"
                      value={option.id}
                      checked={betOptionId === option.id}
                      onChange={() => setBetOptionId(option.id)}
                    />
                    <span>{option.label}</span>
                  </label>
                ))}
              </div>

              <label>
                Bet amount: <strong>{betAmount} coins</strong>
                <input
                  type="range"
                  min={feed.limits.minBet}
                  max={feed.limits.maxBet}
                  value={betAmount}
                  onChange={(event) => setBetAmount(Number(event.target.value))}
                />
              </label>
              <p className="subtle">
                Min {feed.limits.minBet} · Max {feed.limits.maxBet}
              </p>
            </fieldset>

            <fieldset>
              <legend>3. Optional snipe (0 coins)</legend>
              <label>
                Pick a friend
                <select
                  value={snipeTargetUserId ?? ""}
                  onChange={(event) => {
                    const value = event.target.value;
                    setSnipeTargetUserId(value ? Number(value) : null);
                    setSnipeOptionId(null);
                  }}
                >
                  <option value="">No snipe</option>
                  {friends.map((friend) => (
                    <option key={friend.id} value={friend.id}>
                      {friend.avatar_emoji} {friend.handle}
                    </option>
                  ))}
                </select>
              </label>

              <label>
                Guess their vote
                <select
                  value={snipeOptionId ?? ""}
                  disabled={!snipeTargetUserId}
                  onChange={(event) => {
                    const value = event.target.value;
                    setSnipeOptionId(value ? Number(value) : null);
                  }}
                >
                  <option value="">Select an option</option>
                  {feed.options.map((option) => (
                    <option key={`snipe-${option.id}`} value={option.id}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </label>
            </fieldset>

            {submitError && <p className="error-banner">{submitError}</p>}
            {submitSuccess && <p className="success-banner">{submitSuccess}</p>}

            <div className="action-row">
              <button className="brand-btn" disabled={!canSubmit || isSubmitting} type="submit">
                {isSubmitting ? "Locking move..." : "Lock move"}
              </button>
              <Link className="ghost-btn share-btn" to={`/questions/${feed.question.slug}`}>
                Reveal view
              </Link>
              <a className="ghost-btn share-btn" href={whatsappHref} target="_blank" rel="noreferrer">
                Share to WhatsApp
              </a>
            </div>
          </form>
        )}
      </article>
    </section>
  );
}
