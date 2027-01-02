"use client";

import { useEffect } from "react";
import { CheckCircle2, UserPlus, MessageSquare } from "lucide-react";
import ActivityTimestamp from "./activity-timestamp";
import useWorkspaces from "@/features/workspace/hooks/use-workspaces";
import useWorkspaceStore from "@/features/workspace/store/workspace-store";
import { useActivities } from "@/features/activities/hooks/use-activities";

const RecentActivity = () => {
  const activityIcons = {
    task: CheckCircle2,
    member: UserPlus,
    comment: MessageSquare,
  };

  const { data: workspaces = [] } = useWorkspaces();

  const activeWorkspaceId = useWorkspaceStore(
    (state) => state.activeWorkspaceId,
  );

  const setActiveWorkspace = useWorkspaceStore(
    (state) => state.setActiveWorkspace,
  );

  useEffect(() => {
    if (activeWorkspaceId === null && workspaces.length > 0) {
      setActiveWorkspace(workspaces[0].id);
    }
  }, [activeWorkspaceId, setActiveWorkspace, workspaces]);

  
  const {
    data: activities = [],
    isPending,
    isError,
    isSuccess,
  } = useActivities(activeWorkspaceId ?? "");

  {isPending && (

  )}

  {isError && (

  )}

  {isSuccess && activities.length > 0 && (
    
  )}

  return (
    <section className="rounded-xl border border-gray-200 bg-white p-5">
      <h2 className="font-semibold text-gray-900">Recent Activity</h2>
      <p className="mt-1 text-sm text-gray-500">
        Latest updates from your workspace
      </p>

      <div className="mt-6 space-y-6">
        {activities.map((activity) => {
          const ActivityIcon = activityIcons[activity.action];
          return (
            <div key={activity.id} className="flex items-start gap-3">
              <div className="rounded-lg bg-blue-50 p-2 text-blue-600">
                <ActivityIcon size={18} />
              </div>
              <div>
                <p className="text-sm font-medium text-gray-900">
                  <span>{activity.userName}</span> {activity.action}
                </p>
                <p className="mt-1 text-xs text-gray-500">
                  {activity.target} {activity.target && " · "}{" "}
                  <ActivityTimestamp createdAt={activity.createdAt} />
                </p>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
};

export default RecentActivity;
