export type ApplicationStatus = "approved" | "submitted" | "on_work" | "rejected";

export interface AchievementDocument {
  id: number;
  name: string;
  size: number;
}

export interface Achievement {
  categoryCode: string;
  description: string;
  links: string[];
  documents: AchievementDocument[];
}

export interface ApplicationDraft {
  status: "draft";
  title: string;
  revision: string;
  achievements: readonly Achievement[];
}

interface StoryStep {
  date: string | null;
  label: string;
  note: string;
  done: boolean;
}

export interface Application {
  id: number;
  revision: string;
  title?: string;
  authorName: string;
  department: string;
  status: ApplicationStatus;
  date: string;
  story: StoryStep[];
  achievements: readonly Achievement[];
}
