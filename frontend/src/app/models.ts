export interface ParticipantConfig {
  name: string;
  baseUrl: string;
  apiKey: string;
  model: string;
  systemPrompt: string;
  maxSentences?: number; // Optional: 0 or undefined = unlimited
}

export interface DebateRequest {
  topic: string;
  rounds: number;
  participantA: ParticipantConfig;
  participantB: ParticipantConfig;
}

export interface ChatMessage {
  speaker: string;
  side: 'A' | 'B';
  text: string;
  isStreaming: boolean;
}

export interface Model {
  id: string;
  object: string;
  created: number;
  owned_by: string;
}
