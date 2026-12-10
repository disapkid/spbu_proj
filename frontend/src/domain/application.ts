export type ApplicationStatus = "Approved" | "Submitted" | "In Review";

interface StoryStep {
  date: string;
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
  documents?: readonly { name: string; size: number }[];
}
