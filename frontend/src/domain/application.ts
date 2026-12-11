export type ApplicationStatus = "approved" | "submitted" | "on_work" | "rejected";

interface StoryStep {
  date: string | null;
  label: string;
  note: string;
  done: boolean;
}

export interface Application {
  id: number;
  title: string;
  department: string;
  status: ApplicationStatus;
  date: string;
  summary: string;
  story: StoryStep[];
  documents?: readonly { id: number; name: string; size: number }[];
}
