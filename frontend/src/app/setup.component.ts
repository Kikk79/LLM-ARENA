import { Component, EventEmitter, Output, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DebateRequest } from './models';
import { v4 as uuidv4 } from 'uuid';
import { DebateService } from './debate.service';

@Component({
  selector: 'app-setup',
  standalone: true,
  imports: [CommonModule, FormsModule],
  template: `
    <div class="setup-container">
      <h1>LLM Debate Arena Setup</h1>
      
      <div class="form-group topic-section">
        <label>Debate Topic</label>
        <input type="text" [(ngModel)]="config.topic" (change)="saveToStorage()" placeholder="e.g. Is AI conscious?">
        <label>Rounds</label>
        <input type="number" [(ngModel)]="config.rounds" (change)="saveToStorage()" placeholder="10">
      </div>

      <div class="participants-grid">
        <!-- Participant A -->
        <div class="card">
          <h2>Debater A (Left)</h2>
          <div class="form-group">
            <label>Name</label>
            <input [(ngModel)]="config.participantA.name" (change)="saveToStorage()" placeholder="Socrates">
          </div>
          <div class="form-group">
            <label>Base URL</label>
            <input [(ngModel)]="config.participantA.baseUrl" (change)="saveToStorage()" placeholder="http://localhost:1234/v1">
          </div>
          <div class="form-group">
            <label>API Key</label>
            <input [(ngModel)]="config.participantA.apiKey" (change)="saveToStorage()" type="password" placeholder="lm-studio">
          </div>
          <div class="form-group">
            <label>Model</label>
            <input [(ngModel)]="config.participantA.model" (change)="saveToStorage()" placeholder="local-model">
          </div>
          <div class="form-group">
            <label>System Prompt (Persona)</label>
            <textarea [(ngModel)]="config.participantA.systemPrompt" (change)="saveToStorage()" rows="5"></textarea>
          </div>
        </div>

        <!-- Participant B -->
        <div class="card">
          <h2>Debater B (Right)</h2>
          <div class="form-group">
            <label>Name</label>
            <input [(ngModel)]="config.participantB.name" (change)="saveToStorage()" placeholder="Nietzsche">
          </div>
          <div class="form-group">
            <label>Base URL</label>
            <input [(ngModel)]="config.participantB.baseUrl" (change)="saveToStorage()" placeholder="https://openrouter.ai/api/v1">
          </div>
          <div class="form-group">
            <label>API Key</label>
            <input [(ngModel)]="config.participantB.apiKey" (change)="saveToStorage()" type="password" placeholder="sk-...">
          </div>
          <div class="form-group">
            <label>Model</label>
            <input [(ngModel)]="config.participantB.model" (change)="saveToStorage()" placeholder="openai/gpt-3.5-turbo">
          </div>
          <div class="form-group">
            <label>System Prompt (Persona)</label>
            <textarea [(ngModel)]="config.participantB.systemPrompt" (change)="saveToStorage()" rows="5"></textarea>
          </div>
        </div>
      </div>

      <button class="start-btn" (click)="startDebate()" [disabled]="!isValid()">START DEBATE</button>
    </div>
  `,
  styles: [`
    .setup-container { max-width: 1200px; margin: 0 auto; padding: 20px; font-family: sans-serif; }
    .participants-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 20px; }
    .card { background: #f5f5f5; padding: 20px; border-radius: 8px; border: 1px solid #ddd; }
    .form-group { margin-bottom: 15px; display: flex; flex-direction: column; }
    label { font-weight: bold; margin-bottom: 5px; font-size: 0.9rem; }
    input, textarea { padding: 8px; border: 1px solid #ccc; border-radius: 4px; }
    .topic-section { background: #e3f2fd; padding: 20px; border-radius: 8px; }
    .start-btn { width: 100%; padding: 15px; background: #2196f3; color: white; border: none; font-size: 1.2rem; margin-top: 20px; cursor: pointer; border-radius: 4px; }
    .start-btn:disabled { background: #ccc; }
  `]
})
export class SetupComponent implements OnInit {
  @Output() onStart = new EventEmitter<string>();
  private readonly STORAGE_KEY = 'llm_arena_config_v1';

  config: DebateRequest = {
    topic: 'Is Pineapple on Pizza a crime?',
    rounds: 6,
    participantA: {
      name: 'Socrates',
      baseUrl: 'http://localhost:1234/v1',
      apiKey: 'lm-studio',
      model: 'llama-2-7b-chat',
      systemPrompt: 'You are Socrates. You question everything endlessly. You speak briefly but profoundly.'
    },
    participantB: {
      name: 'Gordon Ramsay',
      baseUrl: 'https://openrouter.ai/api/v1',
      apiKey: '',
      model: 'mistralai/mistral-7b-instruct',
      systemPrompt: 'You are Gordon Ramsay. You are angry about bad food. You are very aggressive but knowledgeable.'
    }
  };

  constructor(private debateService: DebateService) {}

  ngOnInit() {
    this.loadFromStorage();
  }

  saveToStorage() {
    try {
      localStorage.setItem(this.STORAGE_KEY, JSON.stringify(this.config));
    } catch (e) {
      console.warn('Failed to save config to localStorage', e);
    }
  }

  loadFromStorage() {
    try {
      const saved = localStorage.getItem(this.STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        // Merge carefully to ensure structure integrity
        this.config = { ...this.config, ...parsed };
      }
    } catch (e) {
      console.warn('Failed to load config from localStorage', e);
    }
  }

  isValid(): boolean {
    return !!this.config.topic && !!this.config.participantA.baseUrl && !!this.config.participantB.baseUrl;
  }

  startDebate() {
    this.saveToStorage(); // Ensure latest state is saved
    const id = uuidv4();
    this.debateService.saveConfig(id, this.config).subscribe({
      next: () => this.onStart.emit(id),
      error: (err) => alert('Failed to start: ' + err.message)
    });
  }
}