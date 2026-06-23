"use client";

import { useParams } from "next/navigation";
import { MetricsCharts } from "@/components/MetricsCharts";

export default function MetricsPage() {
  const params = useParams();
  return <MetricsCharts serverId={params.id as string} />;
}