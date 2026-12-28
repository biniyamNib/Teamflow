import { CheckCircle2, UserPlus, MessageSquare } from "lucide-react";
import { activities } from "../data/activity-data";
import ActivityTimestamp from "./activity-timestamp";

const RecentActivity = () => {
  const activityIcons = {
    task: CheckCircle2,
    member: UserPlus,
    comment: MessageSquare,
  };

  return (
    <section className="rounded-xl border border-gray-200 bg-white p-5">
      <h2 className="font-semibold text-gray-900">Recent Activity</h2>
      <p className="mt-1 text-sm text-gray-500">
        Latest updates from your workspace
      </p>

      <div className="mt-6 space-y-6">
        {activities.map((activity) => {
          const ActivityIcon = activityIcons[activity.type];
          return (
            <div key={activity.id} className="flex items-start gap-3">
              <div className="rounded-lg bg-blue-50 p-2 text-blue-600">
                <ActivityIcon size={18} />
              </div>
              <div>
                <p className="text-sm font-medium text-gray-900">
                  <span>{activity.user}</span> {activity.action}
                </p>
                <p className="mt-1 text-xs text-gray-500">
                  {activity.target} {activity.target && " · "}  <ActivityTimestamp createdAt={activity.createdAt} />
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
