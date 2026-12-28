export function getRelativeTime(createdAt: string, now: number) {
  const createdTime = new Date(createdAt).getTime();

  if (Number.isNaN(createdTime)) {
    return "";
  }

  const diffMS = now - createdTime;

  if (diffMS < 0) {
    return "Just now";
  }

  const diffMinutes = Math.floor(diffMS / (1000 * 60));
  const diffHours = Math.floor(diffMS / (1000 * 60 * 60));
  const diffDays = Math.floor(diffMS / (1000 * 60 * 60 * 24));

  if (diffMinutes < 1) return "Just now";

  if (diffMinutes < 60) {
    return `${diffMinutes} ${diffMinutes === 1 ? "minute" : "minutes"} ago`;
  }

  if (diffHours < 24) {
    return `${diffHours} ${diffHours === 1 ? "hour" : "hours"} ago`;
  }

  if (diffDays < 7) {
    return `${diffDays} ${diffDays === 1 ? "day" : "days"} ago`;
  }

  const diffWeeks = Math.floor(diffDays / 7);

  return `${diffWeeks} ${diffWeeks === 1 ? "week" : "weeks"} ago`;
}