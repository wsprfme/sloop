"use client";

import { useParams } from "next/navigation";
import { FileBrowser } from "@/components/FileBrowser";

export default function FilesPage() {
  const params = useParams();
  return <FileBrowser serverId={params.id as string} />;
}