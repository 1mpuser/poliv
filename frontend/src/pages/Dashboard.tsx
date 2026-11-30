import { Link } from 'react-router';
import { api } from '../api';
import { Icon } from '../components/icons';
import { PlantCard } from '../components/PlantCard';
import { useToast } from '../components/toast';
import { fmtToday } from '../format';
import { lampChipText, plugIssue } from '../lamp';
import type { Lamp, PlantSummary, Status } from '../types';
import { useAsync } from '../useAsync';

/** Сводка «что сделать сейчас» из статусов, посчитанных бэкендом */
function todo(list: PlantSummary[]): { status: Status; text: string } {
  const lines: string[] = [];
  let status: Status = 'ok';
  for (const s of list) {
    const parts: string[] = [];
    if (s.water.status === 'late') parts.push('пора проверить грунт');
    else if (s.water.status === 'soon') parts.push(s.water.due_in_days === 0 ? 'сегодня проверить грунт' : 'скоро проверка грунта');
    if (s.feed.status === 'late') parts.push('пора подкормить');
    else if (s.feed.status === 'soon') parts.push('скоро подкормка');
    // старый ответ без foliar — не падаем
    const foliar = s.foliar?.status ?? 'off';
    if (foliar === 'late') parts.push('пора листовая подкормка');
    else if (foliar === 'soon') parts.push('скоро листовая подкормка');
    if (s.repot.status === 'late') parts.push('пора проверить горшок');
    if (parts.length === 0) continue;
    lines.push(`${s.plant.name}: ${parts.join(', ')}.`);
    if ([s.water.status, s.feed.status, foliar, s.repot.status].includes('late')) status = 'late';
    else if (status !== 'late') status = 'soon';
  }
  return { status, text: lines.length ? lines.join(' ') : 'Все растения в порядке' };
}

/** Растения, которым нужно внимание — сверху: сначала «пора», потом «скоро». */
function priority(s: PlantSummary): number {
  const st = [s.water.status, s.feed.status, s.foliar?.status ?? 'off', s.repot.status];
  if (st.includes('late')) return 0;
  if (st.includes('soon')) return 1;
  return 2;
}

export function Dashboard() {
  const toast = useToast();
  const { data, error, reload } = useAsync(
    () => Promise.all([api.summaries(), api.lamps()]),
    [],
  );
  const [summaries, lamps] = data ?? [undefined, []];

  async function toggle(l: Lamp) {
    try {
      const { is_on, session, previous_ended_at, plug_error } = await api.toggleLampById(l.id);
      reload();
      const base = `${l.name}: ${is_on ? 'включена' : 'выключена'}`;
      toast(plug_error ? `${base}, но розетка не ответила: ${plug_error}` : base, async () => {
        if (is_on) await api.deleteLampSession(session.id);
        else await api.restoreLampEnd(session.id, previous_ended_at);
        reload();
      });
    } catch {
      toast('Не удалось переключить лампу');
    }
  }

  const summary = summaries && todo(summaries);

  return (
    <>
      <header className="page-head">
        <img className="logo" src="/icon.svg" alt="" width={48} height={48} />
        <div className="page-head__grow">
          <h1 className="page-head__title">Мои растения</h1>
          <p className="page-head__sub">{fmtToday()}</p>
        </div>
      </header>

      {error && <p className="todo" data-status="late"><span className="todo__dot" />{error}</p>}

      {summary && summaries!.length > 0 && (
        <p className="todo" data-status={summary.status}>
          <span className="todo__dot" />
          {summary.text}
        </p>
      )}

      {lamps.length > 0 && (
        <div className="toolbar">
          {lamps.map((l) => {
            const issue = plugIssue(l);
            return (
              <button
                className={`chip${issue ? ' chip--error' : ''}`}
                type="button"
                key={l.id}
                aria-pressed={l.is_on}
                data-on={l.is_on}
                onClick={() => toggle(l)}
                title={issue ?? undefined}
              >
                <Icon name="lamp" />
                <span className="chip__text">
                  <span className="chip__label">{lampChipText(l)}</span>
                  {issue && <span className="chip__err">{issue}</span>}
                </span>
              </button>
            );
          })}
        </div>
      )}

      <section className="plant-grid" aria-label="Растения">
        {summaries
          ?.slice()
          .sort((a, b) => priority(a) - priority(b))
          .map((s) => (
            <PlantCard key={s.plant.id} s={s} onChanged={reload} />
          ))}
        {summaries && (
          <Link className="add-card" to="/plants/new">
            <Icon name="plus" />
            Добавить растение
          </Link>
        )}
      </section>
    </>
  );
}
