export interface ParticipantConfig {
  name: string;
  baseUrl: string;
  apiKey: string;
  model: string;
  systemPrompt: string;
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
