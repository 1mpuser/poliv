import { useState, type CSSProperties } from 'react';
import { api } from '../api';
import { fmtDate, fmtTime, isoDay } from '../format';
import { plugIssue } from '../lamp';
import type { FeedMethod, PlantSummary } from '../types';
import { Sheet } from './controls';
import { Icon } from './icons';
import { useToast } from './toast';

interface Props {
  s: PlantSummary;
  /** Перезапросить сводку после действия или отмены */
  onChanged: () => void;
  style?: CSSProperties;
}

const NETWORK_ERROR = 'Не удалось записать. Проверьте интернет и нажмите ещё раз.';

/** «Полить / Подкормить / Лампа» + тост с отменой (поведение из макета) */
export function PlantActions({ s, onChanged, style }: Props) {
  const toast = useToast();
  const [busy, setBusy] = useState<string | null>(null);
  const [done, setDone] = useState<string | null>(null);
  // Какая подкормка открыта в шторке: корневая и листовая — разные действия
  const [feedOpen, setFeedOpen] = useState<FeedMethod | null>(null);
  const plantId = s.plant.id;

  async function run(key: string, action: () => Promise<{ message: string; undo: () => Promise<void> }>) {
    setBusy(key);
    setDone(key);
    window.setTimeout(() => setDone((d) => (d === key ? null : d)), 1200);
    navigator.vibrate?.(15);
    try {
      const { message, undo } = await action();
      onChanged();
      toast(message, async () => {
        try { await undo(); } catch { toast('Не удалось отменить'); }
        onChanged();
      });
    } catch {
      toast(NETWORK_ERROR);
    } finally {
      setBusy(null);
    }
  }

  const water = () =>
    run('water', async () => {
      const { id } = await api.water(plantId);
      return { message: 'Полив записан', undo: () => api.deleteWatering(id) };
    });

  const checkSoil = () =>
    run('check', async () => {
      const { id } = await api.check(plantId);
      return { message: 'Проверка записана', undo: () => api.deleteCheck(id) };
    });

  const lampBrief = s.light.lamp;
  const lampIssue = plugIssue(lampBrief);
  const paused = !!lampBrief?.paused_until;

  const lamp = () =>
    run('lamp', async () => {
      const { is_on, session, previous_ended_at, plug_error } = await api.toggleLamp(plantId);
      const base = `${lampBrief?.name ?? 'Лампа'}: ${is_on ? 'включена' : 'выключена'}`;
      const message = plug_error ? `${base}, но розетка не ответила: ${plug_error}` : base;
      return is_on
        ? { message, undo: () => api.deleteLampSession(session.id) }
        : { message, undo: async () => { await api.restoreLampEnd(session.id, previous_ended_at); } };
    });

  const pauseLamp = () =>
    run('pause', async () => {
      if (paused) {
        await api.resumeLamp(lampBrief!.id);
        return { message: 'Пауза снята', undo: async () => { await api.pauseLamp(lampBrief!.id); } };
      }
      const lamp = await api.pauseLamp(lampBrief!.id);
      const until = lamp.paused_until ? fmtTime(lamp.paused_until) : '';
      return { message: `Лампа погасла до ${until}`, undo: async () => { await api.resumeLamp(lampBrief!.id); } };
    });

  const feed = (fertilizerId: number, method: FeedMethod) => {
    setFeedOpen(null);
    const key = method === 'root' ? 'feed' : 'foliar';
    run(key, async () => {
      const { id } = await api.feed(plantId, fertilizerId, method);
      const message = method === 'root' ? 'Подкормка записана' : 'Листовая подкормка записана';
      return { message, undo: () => api.deleteFeeding(id) };
    });
  };

  // Пауза подкормок (корневой и листовой) до даты; «Отменить» возвращает прежнюю
  const pauseFeeding = (weeks: number | null) => {
    setFeedOpen(null);
    const before = s.plant.feeding_paused_until;
    run('feed', async () => {
      let until: string | null = null;
      if (weeks) {
        const d = new Date();
        d.setDate(d.getDate() + weeks * 7);
        until = isoDay(d);
      }
      await api.pauseFeeding(plantId, until);
      const message = until ? `Подкормки на паузе до ${fmtDate(until)}` : 'Пауза подкормок снята';
      return { message, undo: async () => { await api.pauseFeeding(plantId, before); } };
    });
  };

  const cls = (key: string) => `action${done === key ? ' is-done' : ''}`;

  return (
    <>
      <div className="actions" style={style}>
        <button className={cls('water')} type="button" data-primary disabled={busy === 'water'} onClick={water}>
          <Icon name="water" />Полить
        </button>
        <button className={cls('check')} type="button" disabled={busy === 'check'} onClick={checkSoil}>
          <Icon name="leaf" />Проверил
        </button>
        <button className={cls('feed')} type="button" disabled={busy === 'feed'} onClick={() => setFeedOpen('root')}>
          <Icon name="feed" />Подкормить
        </button>
        <button className={cls('foliar')} type="button" disabled={busy === 'foliar'} onClick={() => setFeedOpen('foliar')}>
          <Icon name="feed" />По листу
        </button>
        <button
          className={`${cls('lamp')}${lampIssue ? ' action--warn' : ''}`}
          type="button"
          aria-pressed={s.lamp.is_on}
          disabled={busy === 'lamp' || !lampBrief}
          title={
            !lampBrief
              ? 'Привяжите лампу в настройках'
              : lampIssue
                ? `Розетка не отвечает: ${lampIssue}`
                : undefined
          }
          onClick={lamp}
        >
          <Icon name="lamp" />
          <span>{lampIssue ? 'Розетка не отвечает' : s.lamp.is_on ? 'Лампа горит' : 'Лампа'}</span>
        </button>
        {lampBrief && lampBrief.has_device && (s.lamp.is_on || paused) && (
          <button
            className={cls('pause')}
            type="button"
            aria-pressed={paused}
            disabled={busy === 'pause'}
            onClick={pauseLamp}
          >
            <Icon name="lamp" />
            <span>{paused ? `пауза до ${fmtTime(lampBrief.paused_until!)}` : 'Пауза 10 мин'}</span>
          </button>
        )}
      </div>
      <Sheet open={feedOpen !== null} onClose={() => setFeedOpen(null)}>
        {feedOpen && (
          <FeedForm key={feedOpen} s={s} method={feedOpen} onSubmit={feed} onPause={pauseFeeding} onCancel={() => setFeedOpen(null)} />
        )}
      </Sheet>
    </>
  );
}

/** Корневая и листовая — отдельные записи: листовая не сбрасывает корневую и не двигает очередь удобрений */
function FeedForm({
  s,
  method,
  onSubmit,
  onPause,
  onCancel,
}: {
  s: PlantSummary;
  method: FeedMethod;
  onSubmit: (fertilizerId: number, method: FeedMethod) => void;
  /** Пауза подкормок на N недель; null — снять */
  onPause: (weeks: number | null) => void;
  onCancel: () => void;
}) {
  const root = method === 'root';
  const title = root ? 'Подкормка' : 'Листовая подкормка';
  // Удобрения растения — только его набор
  // старый ответ может отдать null — не даём find/map упасть
  const fertilizers = s.fertilizers ?? [];
  // Предзаполнено следующим по кругу — у корневой и листовой очереди свои
  const next = root ? s.feed.next : s.foliar?.next;
  const pausedUntil = s.feed.paused_until;
  const [fertId, setFertId] = useState<number | undefined>(next?.id ?? fertilizers[0]?.id);
  const fert = fertilizers.find((f) => f.id === fertId);
  const dose = fert ? (root ? fert.root_dose_ml_per_l : fert.foliar_dose_ml_per_l) : null;

  if (fertilizers.length === 0) {
    return (
      <>
        <h2 className="sheet__title">{title}</h2>
        <p className="sheet__hint">Сначала добавьте удобрение в настройках.</p>
        <button className="btn" type="button" onClick={onCancel}>Закрыть</button>
      </>
    );
  }

  return (
    <form
      style={{ display: 'grid', gap: 16 }}
      onSubmit={(e) => { e.preventDefault(); if (fertId) onSubmit(fertId, method); }}
    >
      <div>
        <h2 className="sheet__title">{title}: {s.plant.name}</h2>
        {next && <p className="sheet__hint">По очереди следующее: {next.name}</p>}
        {!root && <p className="sheet__hint">Считается отдельно от корневой подкормки</p>}
        {pausedUntil && <p className="sheet__hint">Подкормки на паузе до {fmtDate(pausedUntil)}</p>}
      </div>
      <label>
        <span className="label">Удобрение</span>
        <select className="select" value={fertId} onChange={(e) => setFertId(Number(e.target.value))}>
          {fertilizers.map((f) => (
            <option key={f.id} value={f.id}>
              {f.name}{f.npk ? ` (NPK ${f.npk})` : ''}{f.id === next?.id ? ' — по очереди' : ''}
            </option>
          ))}
        </select>
      </label>
      <p className="sheet__hint">
        {dose != null
          ? `Доза${root ? '' : ' по листу'}: ${dose} мл на 1 л воды`
          : 'Доза не указана — заполните её в настройках удобрения'}
      </p>
      <div className="btn-row">
        <button className="btn btn--primary" type="submit" style={{ flex: 1 }}>{root ? 'Записать подкормку' : 'Записать листовую'}</button>
        <button className="btn" type="button" onClick={onCancel}>Отмена</button>
      </div>
      {root && (
        <div>
          <span className="label">Пауза подкормок</span>
          <p className="sheet__hint">Без напоминаний о корневой и листовой, потом снова «пора»</p>
          <div className="btn-row">
            {pausedUntil ? (
              <button className="btn btn--sm" type="button" onClick={() => onPause(null)}>Снять паузу</button>
            ) : (
              [1, 2, 4].map((w) => (
                <button key={w} className="btn btn--sm" type="button" onClick={() => onPause(w)}>
                  {w} {w === 1 ? 'неделя' : 'недели'}
                </button>
              ))
            )}
          </div>
        </div>
      )}
    </form>
  );
}
