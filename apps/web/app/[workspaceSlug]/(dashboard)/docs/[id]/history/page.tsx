"use client";
import { use } from "react";
import { DocHistoryPage } from "@zopn/views/docs";
export default function DocHistoryRoute({params}: {params: Promise<{id: string}>}) { return <DocHistoryPage docId={use(params).id} />; }
