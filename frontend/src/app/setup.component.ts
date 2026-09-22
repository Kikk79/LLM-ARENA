import { Component, EventEmitter, Output, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DebateRequest, Model } from './models';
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
            <input 
              [(ngModel)]="config.participantA.model" 
              (change)="saveToStorage()" 
              (focus)="loadModels('A')"
              list="modelsA"
              placeholder="Click to load models or type manually"
              [disabled]="loadingModelsA">
            <datalist id="modelsA">
              <option *ngFor="let model of modelsA" [value]="model.id">
                {{ model.id }}
              </option>
            </datalist>
            <div *ngIf="loadingModelsA" class="loading-msg">⏳ Loading models...</div>
            <div *ngIf="modelsErrorA" class="error-msg">⚠️ {{ modelsErrorA }}</div>
          </div>
          <div class="form-group">
            <label>System Prompt (Persona)</label>
            <textarea [(ngModel)]="config.participantA.systemPrompt" (change)="saveToStorage()" rows="5"></textarea>
          </div>
          <div class="form-group">
            <label>Max Sentences per Response</label>
            <input 
              type="number" 
              [(ngModel)]="config.participantA.maxSentences" 
              (change)="saveToStorage()" 
              placeholder="Unlimited"
              min="0"
              max="20">
            <small style="color: #666; font-size: 0.8rem; margin-top: 4px;">0 or empty = unlimited</small>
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
            <input 
              [(ngModel)]="config.participantB.model" 
              (change)="saveToStorage()" 
              (focus)="loadModels('B')"
              list="modelsB"
              placeholder="Click to load models or type manually"
              [disabled]="loadingModelsB">
            <datalist id="modelsB">
              <option *ngFor="let model of modelsB" [value]="model.id">
                {{ model.id }}
              </option>
            </datalist>
            <div *ngIf="loadingModelsB" class="loading-msg">⏳ Loading models...</div>
            <div *ngIf="modelsErrorB" class="error-msg">⚠️ {{ modelsErrorB }}</div>
          </div>
          <div class="form-group">
            <label>System Prompt (Persona)</label>
            <textarea [(ngModel)]="config.participantB.systemPrompt" (change)="saveToStorage()" rows="5"></textarea>
          </div>
          <div class="form-group">
            <label>Max Sentences per Response</label>
            <input 
              type="number" 
              [(ngModel)]="config.participantB.maxSentences" 
              (change)="saveToStorage()" 
              placeholder="Unlimited"
              min="0"
              max="20">
            <small style="color: #666; font-size: 0.8rem; margin-top: 4px;">0 or empty = unlimited</small>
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
    .loading-msg { color: #2196f3; font-size: 0.85rem; margin-top: 5px; font-style: italic; }
    .error-msg { color: #f44336; font-size: 0.85rem; margin-top: 5px; }
  `]
})
export class SetupComponent implements OnInit {
  @Output() onStart = new EventEmitter<string>();
  private readonly STORAGE_KEY = 'llm_arena_config_v1';

  // Model loading state
  modelsA: Model[] = [];
  modelsB: Model[] = [];
  loadingModelsA = false;
  loadingModelsB = false;
  modelsErrorA = '';
  modelsErrorB = '';
  private modelsCache = new Map<string, Model[]>();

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

  loadModels(participant: 'A' | 'B') {
    const config = participant === 'A' ? this.config.participantA : this.config.participantB;
    
    // Validate baseUrl
    if (!config.baseUrl || config.baseUrl.trim() === '') {
      if (participant === 'A') {
        this.modelsErrorA = 'Please enter Base URL first';
      } else {
        this.modelsErrorB = 'Please enter Base URL first';
      }
      return;
    }

    // Check cache
    const cacheKey = `${config.baseUrl}|${config.apiKey}`;
    if (this.modelsCache.has(cacheKey)) {
      if (participant === 'A') {
        this.modelsA = this.modelsCache.get(cacheKey)!;
      } else {
        this.modelsB = this.modelsCache.get(cacheKey)!;
      }
      return;
    }

    // Set loading state
    if (participant === 'A') {
      this.loadingModelsA = true;
      this.modelsErrorA = '';
    } else {
      this.loadingModelsB = true;
      this.modelsErrorB = '';
    }

    // Fetch models
    this.debateService.getModels(config.baseUrl, config.apiKey).subscribe({
      next: (models) => {
        if (participant === 'A') {
          this.modelsA = models;
          this.loadingModelsA = false;
        } else {
          this.modelsB = models;
          this.loadingModelsB = false;
        }
        this.modelsCache.set(cacheKey, models);
      },
      error: (err) => {
        const errorMsg = err.status === 0 
          ? 'Provider offline or unreachable'
          : err.error?.message || 'Failed to fetch models';
        
        if (participant === 'A') {
          this.modelsErrorA = errorMsg;
          this.loadingModelsA = false;
        } else {
          this.modelsErrorB = errorMsg;
          this.loadingModelsB = false;
        }
      }
    });
  }
}