let toasts = $state([]);

export function getToasts() {
  return toasts;
}

export function showToast(title, subtitle = '', tone = 'success') {
  const id = 't_' + Date.now() + '_' + Math.random().toString(36).slice(2, 6);
  toasts = [...toasts, { id, title, subtitle, tone }].slice(-2);
  setTimeout(() => {
    dismissToast(id);
  }, 3000);
}

export function dismissToast(id) {
  toasts = toasts.filter((t) => t.id !== id);
}
