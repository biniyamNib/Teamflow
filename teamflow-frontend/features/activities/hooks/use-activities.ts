import { useQuery } from "@tanstack/react-query";
import { getActivities } from "../services/activity-service";

export const useActivities = (workspaceId: string) => {
  return useQuery({
    queryKey: ["activities", workspaceId],
    queryFn: () => getActivities(workspaceId),
    enabled: Boolean(workspaceId),
  });
};
