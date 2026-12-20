import { useState } from 'react';
import { api } from '../api';
import { dayLabel, fmtHours, fmtNumber, fmtTime, isoDay } from '../format';
import type { EventType, HistoryEvent } from '../types';
import { useAsync } from '../useAsync';
import { DateField } from './DateField';
import { Icon, type IconName } from './icons';

const FILTERS: { value: EventType | 'all'; label: string }[] = [
  { value: 'all', label: 'Все' },
  { value: 'water', label: 'Полив' },
  { value: 'check', label: 'Проверка грунта' },
  { value: 'feed', label: 'Подкормка' },
  { value: 'lamp', label: 'Лампа' },
  { value: 'repot', label: 'Пересадка' },
];

function describe(e: HistoryEvent): { title: string; note: string } {
  const extra = e.note ? [e.note] : [];
  switch (e.type) {
    case 'water':
      return { title: 'Полив', note: extra.join('') };
    case 'check':
      return { title: 'Проверка грунта', note: extra.join('') };
    case 'feed':
      return {
        title: e.method === 'foliar' ? 'Листовая подкормка' : 'Подкормка',
        note: [e.fertilizer_name ?? 'удобрение удалено', ...extra].join(', '),
      };
    case 'lamp':
      return {
        title: e.lamp_name ?? 'Лампа',
        note: e.ended_at
          ? `${fmtTime(e.at)}–${fmtTime(e.ended_at)}, ${fmtHours(e.hours ?? 0)} ч`
          : `Горит с ${fmtTime(e.at)}`,
      };
    case 'repot': {
      const sizes =
        e.pot_size_before != null && e.pot_size_after != null
          ? `Из горшка ${fmtNumber(e.pot_size_before)} л в ${fmtNumber(e.pot_size_after)} л`
          : e.pot_size_after != null ? `В горшок ${fmtNumber(e.pot_size_after)} л` : '';
      return { title: 'Пересадка', note: [sizes, ...extra].filter(Boolean).join(', ') };
    }
  }
}

const ICON: Record<EventType, IconName> = {
  water: 'water',
  check: 'leaf',
  feed: 'feed',
  lamp: 'lamp',
  repot: 'repot',
};

/** Сколько событий показывать сразу и сколько добавлять по нажатию «Показать ещё». */
const PAGE = 20;
const MORE = 50;

/** Лента событий растения с фильтром по типу и диапазону дат. version — повод перезапросить. */
export function History({ plantId, version }: { plantId: number; version: number }) {
  const [filter, setFilter] = useState<EventType | 'all'>('all');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  const [limit, setLimit] = useState(PAGE);
  const { data: events, error } = useAsync(
    () => api.history(plantId, { types: filter === 'all' ? undefined : [filter], from, to }),
    [plantId, filter, from, to, version],
  );

  const all = events ?? [];
  const shown = all.slice(0, limit);
  const today = isoDay(new Date());
  const fromMax = to && to < today ? to : today;
  const items: React.ReactNode[] = [];
  let lastDay = '';
  for (const e of shown) {
    const d = new Date(e.at);
    const day = d.toDateString();
    if (day !== lastDay) {
      items.push(<li key={`d-${day}`} className="tl-day">{dayLabel(d)}</li>);
      lastDay = day;
    }
    const { title, note } = describe(e);
    items.push(
      <li key={`${e.type}-${e.id}`} className="tl-item" data-type={e.type}>
        <span className="tl-ico"><Icon name={ICON[e.type]} /></span>
        <span>
          <span className="tl-title">{title}</span>
          {note && <><br /><span className="tl-note">{note}</span></>}
        </span>
        <time className="tl-time" dateTime={e.at}>{fmtTime(e.at)}</time>
      </li>,
    );
  }

  return (
    <section className="section">
      <h2 className="section__title">История</h2>
      <div className="chips" role="toolbar" aria-label="Фильтр событий">
        {FILTERS.map((f) => (
          <button key={f.value} className="chip" type="button" aria-pressed={filter === f.value} onClick={() => { setFilter(f.value); setLimit(PAGE); }}>
            {f.label}
          </button>
        ))}
      </div>
      <div className="date-range">
        <DateField
          label="С" title="Начало периода" value={from} max={fromMax}
          onChange={(v) => { setFrom(v); setLimit(PAGE); }}
        />
        <DateField
          label="По" title="Конец периода" value={to} min={from || undefined} max={today}
          onChange={(v) => { setTo(v); setLimit(PAGE); }}
        />
        <button className="btn btn--sm btn--ghost date-range__reset" type="button" disabled={!from && !to} onClick={() => { setFrom(''); setTo(''); setLimit(PAGE); }}>
          Сбросить
        </button>
      </div>
      <div className="panel">
        {error && <p className="form-error">{error}</p>}
        {events && events.length === 0 && <p className="empty">Событий нет</p>}
        <ol className="timeline">{items}</ol>
        {all.length > shown.length && (
          <p className="timeline__more">
            <span className="timeline__count">Показано {shown.length} из {all.length}</span>
            <button className="btn btn--sm" type="button" onClick={() => setLimit((n) => n + MORE)}>
              Показать ещё
            </button>
          </p>
        )}
      </div>
    </section>
  );
}
