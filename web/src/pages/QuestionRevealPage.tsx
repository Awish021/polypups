import { useEffect, useMemo, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { fetchQuestionReveal, type QuestionOption, type QuestionRevealResponse } from "../api/client";
import { useAuth } from "../auth/AuthProvider";

function optionLabel(options: QuestionOption[], optionID: number): string {
  const option = options.find((item) => item.id === optionID);
  return option ? option.label : `Option ${optionID}`;
}

export function QuestionRevealPage() {
  const { session } = useAuth();
  const { slug = "" } = useParams();
  const [reveal, setReveal] = useState<QuestionRevealResponse | null>(null);
  const [isLoading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    if (!session || !slug) {
      return;
    }

    async function loadReveal() {
      try {
        setLoading(true);
        const data = await fetchQuestionReveal(session.token, slug);
        if (!active) {
          return;
        }
        setReveal(data);
        setError(null);
      } catch (loadError) {
        if (!active) {
          return;
        }
        const message = loadError instanceof Error ? loadError.message : "Could not load reveal";
        setError(message);
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    void loadReveal();
    return () => {
      active = false;
    };
  }, [session, slug]);

  const snipers = useMemo(() => reveal?.participants.filter((participant) => participant.successfulSnipe) ?? [], [reveal]);

  return (
    <section className="panel-grid reveal-grid">
      <article className="panel card-glass">
        <p className="kicker">Round Reveal</p>
        {isLoading && <p className="subtle">Loading reveal...</p>}
        {error && <p className="error-banner">{error}</p>}
        {!isLoading && !error && reveal && (
          <>
            <h1>{reveal.question.title}</h1>
            <p className="subtle">{reveal.question.description}</p>
            <p>
              Winning crowd answer: <strong>{optionLabel(reveal.options, reveal.winningOptionId)}</strong>
            </p>
            <p className="subtle">
              Pool {reveal.question.totalBetCoins} · Creator fee {reveal.question.creatorFeeCoins} · Net pool {reveal.question.netPoolCoins}
            </p>
            <Link className="ghost-btn share-btn" to="/dashboard">
              Back to dashboard
            </Link>
          </>
        )}
      </article>

      {!isLoading && !error && reveal && (
        <article className="panel card-glass">
          <h2>Who won and lost</h2>
          <ul className="reveal-list">
            {reveal.participants.map((participant) => (
              <li key={participant.userId}>
                <div>
                  <strong>
                    {participant.avatarEmoji} {participant.handle}
                  </strong>
                  <p>
                    Vote {optionLabel(reveal.options, participant.voteOptionId)} · Bet {optionLabel(reveal.options, participant.betOptionId)} · Stake {participant.betAmount}
                  </p>
                </div>
                <div className={participant.wonBet ? "result-chip win" : "result-chip lose"}>
                  {participant.wonBet ? `+${participant.payoutCoins}` : "Miss"}
                </div>
              </li>
            ))}
          </ul>
        </article>
      )}

      {!isLoading && !error && reveal && (
        <article className="panel card-glass">
          <h2>Snipes</h2>
          {snipers.length === 0 && <p className="subtle">No successful snipes this round.</p>}
          {snipers.length > 0 && (
            <ul className="reveal-list">
              {snipers.map((participant) => (
                <li key={`snipe-${participant.userId}`}>
                  <strong>
                    {participant.avatarEmoji} {participant.handle}
                  </strong>
                  <span className="result-chip win">Hit</span>
                </li>
              ))}
            </ul>
          )}
        </article>
      )}
    </section>
  );
}
