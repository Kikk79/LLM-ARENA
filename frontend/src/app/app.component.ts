import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { SetupComponent } from './setup.component';
import { ArenaComponent } from './arena.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, SetupComponent, ArenaComponent],
  template: `
    <div class="main-layout">
      <app-setup *ngIf="!activeSessionId" (onStart)="startSession($event)"></app-setup>
      <app-arena *ngIf="activeSessionId" [sessionId]="activeSessionId"></app-arena>
    </div>
  `,
  styles: [`
    .main-layout { font-family: 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; }
  `]
})
export class AppComponent {
  activeSessionId: string | null = null;

  startSession(id: string) {
    this.activeSessionId = id;
  }
}
