"use client";

import { useParams } from "next/navigation";
import { ProcessPanel } from "@/components/ProcessPanel";

export default function ProcessesPage() {
  const params = useParams();
  return <ProcessPanel serverId={params.id as string} />;
}