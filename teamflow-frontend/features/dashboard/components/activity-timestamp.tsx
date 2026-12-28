"use client";

import { useEffect, useState } from "react";
import { getRelativeTime } from "../utils/relative-time";

type ActivityTimestampProps = {
  createdAt: string;
};

const ActivityTimestamp = ({ createdAt }: ActivityTimestampProps) => {
  const [currentTime, setCurrentTime] = useState<number | null>(null);

  useEffect(() => {
    setCurrentTime(Date.now());
  }, []);

  if (currentTime === null) {
    return <>Loading...</>;
  }

  return <>{getRelativeTime(createdAt, currentTime)}</>;
};

export default ActivityTimestamp;