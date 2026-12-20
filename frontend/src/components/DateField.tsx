import { useEffect, useRef, useState, type ReactNode } from 'react';
import { isoDay, parseDate } from '../format';
import { Icon } from './icons';

const WEEKDAYS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];

const monthFmt = new Intl.DateTimeFormat('ru-RU', { month: 'long', year: 'numeric' });
const dayFmt = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' });
const shortFmt = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short', year: 'numeric' });

/** '2026-12-20' → «20 дек. 2026» для поля */
function display(iso: string): string {
  return shortFmt.format(parseDate(iso)).replace(/\s*г\.$/, '');
}

function monthTitle(date: Date): string {
  const s = monthFmt.format(date).replace(/\s*г\.$/, '');
  return s.charAt(0).toUpperCase() + s.slice(1);
}

interface DateFieldProps {
  /** Короткая подпись над полем: «С», «По» */
  label: string;
  /** Заголовок календаря: «Начало периода» */
  title: string;
  /** YYYY-MM-DD или пустая строка */
  value: string;
  onChange: (value: string) => void;
  min?: string;
  max?: string;
}

/** Поле даты с компактным календарём в стиле приложения (вместо системного input[type=date]). */
export function DateField({ label, title, value, onChange, min, max }: DateFieldProps) {
  const [open, setOpen] = useState(false);

  return (
    <>
      <div className="date-field-wrap">
        <span className="date-field__label">{label}</span>
        <button
          type="button"
          className="date-field"
          aria-haspopup="dialog"
          aria-label={`${title}: ${value ? display(value) : 'не выбрано'}`}
          onClick={() => setOpen(true)}
        >
          <Icon name="calendar" />
          <span className={value ? 'date-field__value' : 'date-field__value date-field__value--empty'}>
            {value ? display(value) : 'не выбрано'}
          </span>
        </button>
      </div>
      <DatePopover open={open} onClose={() => setOpen(false)} title={title}>
        <Calendar
          value={value}
          min={min || undefined}
          max={max || undefined}
          onPick={(v) => { onChange(v); setOpen(false); }}
          onClear={() => { onChange(''); setOpen(false); }}
          onClose={() => setOpen(false)}
        />
      </DatePopover>
    </>
  );
}

/** Маленький немодальный по виду, но модальный по поведению календарь-попап. */
function DatePopover({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      className="date-pop"
      onClose={onClose}
      onClick={(e) => { if (e.target === ref.current) onClose(); }}
    >
      {open && (
        <div className="date-pop__body">
          <h2 className="date-pop__title">{title}</h2>
          {children}
        </div>
      )}
    </dialog>
  );
}

function Calendar({
  value,
  min,
  max,
  onPick,
  onClear,
  onClose,
}: {
  value: string;
  min?: string;
  max?: string;
  onPick: (iso: string) => void;
  onClear: () => void;
  onClose: () => void;
}) {
  const todayIso = isoDay(new Date());
  const [view, setView] = useState(() => {
    const base = value
      ? parseDate(value)
      : max && todayIso > max ? parseDate(max)
        : min && todayIso < min ? parseDate(min)
          : new Date();
    return new Date(base.getFullYear(), base.getMonth(), 1);
  });
  const y = view.getFullYear();
  const m = view.getMonth();
  const offset = (new Date(y, m, 1).getDay() + 6) % 7; // понедельник — первый столбец
  const cells = Array.from({ length: 42 }, (_, i) => new Date(y, m, 1 - offset + i));
  const disabled = (iso: string) => (!!min && iso < min) || (!!max && iso > max);
  const todayDisabled = disabled(todayIso);

  return (
    <div className="calendar">
      <div className="calendar__head">
        <button
          type="button"
          className="icon-btn calendar__nav"
          aria-label="Предыдущий месяц"
          onClick={() => setView(new Date(y, m - 1, 1))}
        >
          <Icon name="back" />
        </button>
        <span className="calendar__month" aria-live="polite">{monthTitle(view)}</span>
        <button
          type="button"
          className="icon-btn calendar__nav"
          aria-label="Следующий месяц"
          onClick={() => setView(new Date(y, m + 1, 1))}
        >
          <Icon name="chev" />
        </button>
      </div>

      <div className="calendar__weekdays" aria-hidden="true">
        {WEEKDAYS.map((w) => <span key={w} className="calendar__weekday">{w}</span>)}
      </div>

      <div className="calendar__grid">
        {cells.map((d) => {
          const iso = isoDay(d);
          const isDisabled = disabled(iso);
          const isSelected = iso === value;
          const isOutside = d.getMonth() !== m;
          return (
            <button
              key={iso}
              type="button"
              className="calendar__day"
              disabled={isDisabled}
              aria-label={dayFmt.format(d)}
              aria-pressed={isSelected}
              aria-current={iso === todayIso ? 'date' : undefined}
              data-outside={isOutside || undefined}
              data-today={iso === todayIso || undefined}
              data-selected={isSelected || undefined}
              onClick={() => onPick(iso)}
            >
              {d.getDate()}
            </button>
          );
        })}
      </div>

      <div className="calendar__actions">
        <button type="button" className="btn btn--sm btn--ghost" disabled={!value} onClick={onClear}>
          Сбросить
        </button>
        <button
          type="button"
          className="btn btn--sm btn--ghost"
          disabled={todayDisabled}
          onClick={() => onPick(todayIso)}
        >
          Сегодня
        </button>
        <button type="button" className="btn btn--sm calendar__close" onClick={onClose}>
          Закрыть
        </button>
      </div>
    </div>
  );
}
