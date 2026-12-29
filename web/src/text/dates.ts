// today only the time, otherwise the day as well
export const when = (seconds: number) => {
  const d = new Date(seconds * 1000),
    t = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  return d.toDateString() === new Date().toDateString()
    ? t
    : d.toLocaleDateString([], { day: 'numeric', month: 'short' }) + ', ' + t;
};
