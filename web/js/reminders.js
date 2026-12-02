

const POLL_MS = 60_000;
const STORAGE_KEY = 'dismissedReminders';

const container = document.getElementById('reminders');
const shown = new Map();

function loadDismissed() {
  try {
    return new Set(JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]'));
  } catch {
    return new Set();
  }
}

function saveDismissed(set) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify([...set].slice(-100)));
  } catch {
  }
}

const dismissed = loadDismissed();

const keyOf = (reminder) => `${reminder.id}|${reminder.interview_date}`;

function relativeText(date) {
  const minutes = Math.round((date.getTime() - Date.now()) / 60000);
  if (minutes <= 0) return 'Уже начинается';
  if (minutes < 60) return `Через ${minutes} мин`;
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return m ? `Через ${h} ч ${m} мин` : `Через ${h} ч`;
}

function absoluteText(date) {
  return date.toLocaleString('ru-RU', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function dismiss(key) {
  dismissed.add(key);
  saveDismissed(dismissed);
  const entry = shown.get(key);
  if (entry) {
    entry.el.remove();
    shown.delete(key);
  }
}

function createReminder(reminder, key, date) {
  const el = document.createElement('article');
  el.className = 'reminder';

  const head = document.createElement('div');
  head.className = 'reminder-head';

  const title = document.createElement('strong');
  title.textContent = 'Скоро собеседование';

  const close = document.createElement('button');
  close.type = 'button';
  close.className = 'reminder-close';
  close.setAttribute('aria-label', 'Закрыть напоминание');
  close.textContent = '✕';
  close.addEventListener('click', () => dismiss(key));

  head.append(title, close);

  const who = document.createElement('p');
  who.className = 'reminder-who';
  who.textContent = `${reminder.company} — ${reminder.position}`;

  const when = document.createElement('p');
  when.className = 'reminder-when';
  when.append(absoluteText(date));

  const leftEl = document.createElement('span');
  leftEl.className = 'reminder-left';
  when.append(leftEl);

  el.append(head, who, when);
  return { el, leftEl };
}

function sync(reminders) {
  const active = new Map();
  for (const reminder of reminders) {
    const date = new Date(reminder.interview_date);
    if (!Number.isNaN(date.getTime())) {
      active.set(keyOf(reminder), { reminder, date });
    }
  }

  for (const [key, entry] of shown) {
    if (!active.has(key)) {
      entry.el.remove();
      shown.delete(key);
    }
  }

  for (const [key, { reminder, date }] of active) {
    if (dismissed.has(key)) continue;

    let entry = shown.get(key);
    if (!entry) {
      entry = createReminder(reminder, key, date);
      shown.set(key, entry);
      container.append(entry.el);
    }
    entry.leftEl.textContent = relativeText(date);
  }
}

let seq = 0;

export async function refreshReminders() {
  if (!container) return;

  const mine = ++seq;
  try {
    const response = await fetch('/api/reminders');
    if (!response.ok) return;

    const data = await response.json();
    if (mine !== seq) return;

    sync(Array.isArray(data) ? data : []);
  } catch {
  }
}

export function initReminders() {
  if (!container) return;

  refreshReminders();
  setInterval(refreshReminders, POLL_MS);

  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) refreshReminders();
  });
}