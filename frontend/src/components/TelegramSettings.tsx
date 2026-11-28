import { useEffect, useState } from 'react';
import { api, type TelegramSettingsState } from '../api';
import { Field } from './controls';

export function TelegramSettings() {
  const [state, setState] = useState<TelegramSettingsState>();
  const [token, setToken] = useState('');
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      await action();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось обновить настройки Telegram');
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void run(async () => setState(await api.telegramSettings()));
  }, []);

  return (
    <div className="form-group">
      <p className="field__hint">В 12:00 по Москве бот напомнит о проверке грунта у растений в красной зоне.</p>
      {state?.connected ? (
        <>
          <p>Подключён бот @{state.bot_username}</p>
          <label>
            <input
              type="checkbox"
              disabled={busy}
              checked={state.include_feeding}
              onChange={(event) => {
                const enabled = event.target.checked;
                void run(async () => {
                  await api.setTelegramFeeding(enabled);
                  setState({ ...state, include_feeding: enabled });
                });
              }}
            />{' '}Напоминать, если пора подкормить и прошло семь дней
          </label>
          <div className="btn-row">
            <button className="btn btn--sm" type="button" disabled={busy} onClick={() => void run(async () => {
              await api.testTelegram();
              setNotice('Проверочное сообщение отправлено');
            })}>Отправить проверочное сообщение</button>
            <button className="btn btn--sm btn--danger" type="button" disabled={busy} onClick={() => void run(async () => {
              await api.disconnectTelegram();
              setState({ connected: false, include_feeding: false });
            })}>Отключить</button>
          </div>
        </>
      ) : state?.link ? (
        <>
          <p className="field__hint">Откройте бота, нажмите «Старт» в личном чате и вернитесь сюда.</p>
          <div className="btn-row">
            <a className="btn btn--sm" href={state.link} target="_blank" rel="noreferrer">Открыть бота в Telegram</a>
            <button className="btn btn--sm" type="button" disabled={busy} onClick={() => void run(async () => {
              try {
                setState(await api.connectTelegram());
              } catch (err) {
                setState(await api.telegramSettings());
                throw err;
              }
            })}>Проверить подключение</button>
            <button className="btn btn--sm" type="button" disabled={busy} onClick={() => void run(async () => {
              await api.disconnectTelegram();
              setState({ connected: false, include_feeding: false });
            })}>Отменить</button>
          </div>
        </>
      ) : state ? (
        <>
          <Field label="Токен бота" hint="Создайте отдельного бота в @BotFather и вставьте его токен.">
            {(id) => <input id={id} className="input" type="password" value={token}
              autoComplete="off" disabled={busy} onChange={(event) => setToken(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') event.preventDefault();
              }} />}
          </Field>
          <div className="btn-row">
            <button className="btn btn--sm" type="button" disabled={busy || !token.trim()} onClick={() => void run(async () => {
              setState(await api.configureTelegram(token.trim()));
              setToken('');
            })}>Сохранить токен</button>
          </div>
        </>
      ) : (
        <button className="btn btn--sm" type="button" disabled={busy}
          onClick={() => void run(async () => setState(await api.telegramSettings()))}>
          {busy ? 'Загружаем настройки…' : 'Повторить загрузку'}
        </button>
      )}
      {error && <p className="field__hint" role="alert">{error}</p>}
      {notice && <p className="field__hint" role="status">{notice}</p>}
    </div>
  );
}
