import { Component, Input, OnDestroy, OnInit, ViewChild, ElementRef, AfterViewChecked, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { DebateService } from './debate.service';
import { ChatMessage } from './models';

@Component({
  selector: 'app-arena',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="arena-container">
      <div class="header">
        <h2>Debate in Progress</h2>
        <button (click)="stop()" class="stop-btn">STOP DEBATE</button>
      </div>
      
      <div class="chat-window" #scrollContainer>
        <!-- Only show messages that have content OR are currently streaming with thinking indicator -->
        <div *ngFor="let msg of getVisibleMessages()" class="message-row" [ngClass]="{'row-left': msg.side === 'A', 'row-right': msg.side === 'B'}">
          <div class="avatar">
            {{ msg.speaker.substring(0, 1) }}
          </div>
          <div class="bubble">
            <div class="name">{{ msg.speaker }}</div>
            <div class="content" *ngIf="msg.text">{{ msg.text }}</div>
            <div class="thinking" *ngIf="!msg.text && msg.isStreaming">Thinking...</div>
          </div>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .arena-container { max-width: 1200px; margin: 0 auto; height: 90vh; display: flex; flex-direction: column; padding: 20px; }
    .header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
    .stop-btn { background: #f44336; color: white; border: none; padding: 10px 20px; border-radius: 4px; cursor: pointer; }
    
    .chat-window { 
      flex: 1; 
      background: #fff; 
      border: 1px solid #ddd; 
      border-radius: 8px; 
      padding: 20px; 
      overflow-y: auto; 
      display: flex;
      flex-direction: column;
      gap: 15px;
    }

    .message-row { display: flex; gap: 10px; max-width: 80%; }
    .row-left { align-self: flex-start; flex-direction: row; }
    .row-right { align-self: flex-end; flex-direction: row-reverse; }

    .avatar { 
      width: 40px; height: 40px; 
      border-radius: 50%; 
      background: #ddd; 
      display: flex; align-items: center; justify-content: center; 
      font-weight: bold; 
      flex-shrink: 0;
    }
    .row-left .avatar { background: #2196f3; color: white; }
    .row-right .avatar { background: #ff9800; color: white; }

    .bubble { padding: 15px; border-radius: 12px; background: #f0f0f0; line-height: 1.5; }
    .row-left .bubble { background: #e3f2fd; border-top-left-radius: 0; }
    .row-right .bubble { background: #fff3e0; border-top-right-radius: 0; }

    .name { font-size: 0.8rem; font-weight: bold; margin-bottom: 5px; color: #666; }
    .content { white-space: pre-wrap; }
    .thinking { font-style: italic; color: #999; }
  `]
})
export class ArenaComponent implements OnInit, OnDestroy, AfterViewChecked {
  @Input() sessionId!: string;
  messages: ChatMessage[] = [];
  eventSource?: EventSource;
  currentSpeaker: string | null = null;

  @ViewChild('scrollContainer') private scrollContainer!: ElementRef;

  constructor(private debateService: DebateService, private cdr: ChangeDetectorRef) {}

  getVisibleMessages() {
    // Only show messages that have actual content, or are currently being streamed
    return this.messages.filter(msg => {
      // Show if has text content
      if (msg.text && msg.text.trim().length > 0) return true;
      // Show if actively streaming (will display "Thinking...")
      if (msg.isStreaming) return true;
      // Otherwise hide
      return false;
    });
  }

  ngOnInit() {
    if (!this.sessionId) return;

    const url = this.debateService.getStreamUrl(this.sessionId);
    this.eventSource = new EventSource(url);

    this.eventSource.addEventListener('turn_start', (e: MessageEvent) => {
      const data = JSON.parse(e.data);
      console.log('[turn_start]', data);
      this.currentSpeaker = data.speaker;
      // Only prepare message slot, will be shown when first chunk arrives
      this.messages.push({
        speaker: data.speaker,
        side: data.side as 'A' | 'B',
        text: '',
        isStreaming: true
      });
      this.cdr.detectChanges();
    });

    this.eventSource.addEventListener('chunk', (e: MessageEvent) => {
      const data = JSON.parse(e.data);
      console.log('[chunk]', data, 'Current messages:', this.messages.map(m => ({speaker: m.speaker, side: m.side, streaming: m.isStreaming, textLength: m.text.length})));
      
      // Find the LAST message that matches this chunk's side and is currently streaming
      // We search backwards because the latest message for this side is most recent
      for (let i = this.messages.length - 1; i >= 0; i--) {
        const msg = this.messages[i];
        if (msg.side === data.side && msg.isStreaming) {
          msg.text += data.text;
          console.log(`[chunk] Added to message ${i}:`, msg.speaker);
          this.cdr.detectChanges();
          return;
        }
      }
      
      console.error('[chunk] No matching streaming message found for side:', data.side, 'All messages:', this.messages);
    });

    this.eventSource.addEventListener('turn_end', (e: MessageEvent) => {
      const data = JSON.parse(e.data);
      console.log('[turn_end]', data, 'Messages:', this.messages.map(m => ({speaker: m.speaker, side: m.side, streaming: m.isStreaming, textLength: m.text.length})));
      
      // Find the streaming message with matching side and mark it as complete
      for (let i = this.messages.length - 1; i >= 0; i--) {
        const msg = this.messages[i];
        if (msg.side === data.side && msg.isStreaming) {
          msg.isStreaming = false;
          console.log(`[turn_end] Completed message ${i}:`, msg.speaker, 'Text length:', msg.text.length);
          
          // Warn if message is empty - this indicates a problem
          if (!msg.text || msg.text.trim().length === 0) {
            console.error('[turn_end] WARNING: Message completed but has no text!', msg);
          }
          break;
        }
      }
      
      this.currentSpeaker = null;
      this.cdr.detectChanges();
    });

    this.eventSource.addEventListener('error', (e: any) => {
      console.error('SSE Error', e);
      let errorMsg = 'Stream connection lost or error occurred';
      if (e.data) {
        try {
          const parsed = JSON.parse(e.data);
          if (parsed.error) errorMsg = parsed.error;
        } catch(err) {}
      }
      
      if (this.currentSpeaker) {
        const lastMsg = this.messages.find(m => m.side === this.currentSpeaker && m.isStreaming);
        if (lastMsg) {
          lastMsg.text += `\n\n[ERROR: ${errorMsg}]`;
          lastMsg.isStreaming = false;
        }
      } else {
        alert('Debate Error: ' + errorMsg);
      }
      
      this.stop();
      this.cdr.detectChanges();
    });

    this.eventSource.addEventListener('done', () => {
      this.stop();
      this.cdr.detectChanges();
    });
  }

  ngAfterViewChecked() {
    this.scrollToBottom();
  }

  scrollToBottom(): void {
    try {
      this.scrollContainer.nativeElement.scrollTop = this.scrollContainer.nativeElement.scrollHeight;
    } catch(err) { }
  }

  stop() {
    if (this.eventSource) {
      this.eventSource.close();
      this.eventSource = undefined;
    }
    
    // Fix any messages that are stuck in 'Thinking...' state
    this.messages.forEach(m => {
      if (m.isStreaming) {
        m.isStreaming = false;
        if (!m.text) {
          m.text = '[Turn cancelled or stream stopped]';
        }
      }
    });
    
    this.currentSpeaker = null;
  }

  ngOnDestroy() {
    this.stop();
  }
}
