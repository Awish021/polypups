import { useEffect, useState } from "react";
import { fetchLeaderboard, type LeaderboardEntry } from "../api/client";
import { useAuth } from "../auth/AuthProvider";

export function LeaderboardPage() {
  const { session } = useAuth();
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [isLoading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    if (!session) {
      return;
    }

    async function loadLeaderboard() {
      try {
        setLoading(true);
        const nextEntries = await fetchLeaderboard(session.token);
        if (active) {
          setEntries(nextEntries);
          setError(null);
        }
      } catch (fetchError) {
        if (active) {
          const message = fetchError instanceof Error ? fetchError.message : "Could not load leaderboard";
          setError(message);
        }
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    void loadLeaderboard();
    return () => {
      active = false;
    };
  }, [session]);

  return (
    <section className="panel card-glass">
      <p className="kicker">Leaderboard</p>
      <h1>Crowd standings</h1>
      {isLoading && <p className="subtle">Loading leaderboard...</p>}
      {error && <p className="error-banner">{error}</p>}
      {!isLoading && !error && (
        <ol className="leaderboard-list">
          {entries.map((entry) => (
            <li key={entry.id}>
              <span aria-hidden>{entry.avatar_emoji}</span>
              <div>
                <strong>{entry.handle}</strong>
                <p>
                  {entry.coins_balance} coins · {entry.streak} streak · {entry.badges_count} badges
                </p>
              </div>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
