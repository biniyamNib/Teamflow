'use client'

import { Building2, ArrowRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useRouter } from "next/navigation";

type WorkspaceCardProps = {
  id: string;
  name: string;
  description: string;
  role: string;
  createdAt: string;
};

const WorkspaceCard = ({
  id,
  name,
  description,
  role,
  createdAt,
}: WorkspaceCardProps) => {
  const router = useRouter();
  
  return (
    <article className="group rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition-all hover:border-blue-300 hover:shadow-md">
      <div className="flex items-start justify-between">
        <div className="flex size-12 items-center justify-center rounded-lg bg-blue-50 text-blue-600">
          <Building2 size={24} />
        </div>

        <span className="rounded-full bg-slate-100 px-3 py-1 text-xs font-medium capitalize text-slate-600">
          {role}
        </span>
      </div>

      <div className="mt-5">
        <h3 className="text-lg font-semibold text-slate-900">
          {name}
        </h3>

        <p className="mt-2 min-h-10 text-sm leading-5 text-slate-500">
          {description || "No description provided."}
        </p>
      </div>

      <div className="mt-5 flex items-center justify-between border-t border-slate-100 pt-4">
        <span className="text-xs text-slate-400">
          Created {new Date(createdAt).toLocaleDateString()}
        </span>

        <Button variant="outline" size="sm" onClick={() => router.push(`/workspaces/${id}`)}>
          Open workspace
          <ArrowRight size={15} className="ml-2" />
        </Button>
      </div>
    </article>
  );
};

export default WorkspaceCard;
