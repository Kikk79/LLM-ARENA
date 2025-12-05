import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { DebateRequest } from './models';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class DebateService {
  private apiUrl = 'http://localhost:8080/api';

  constructor(private http: HttpClient) { }

  saveConfig(id: string, config: DebateRequest): Observable<any> {
    return this.http.post(`${this.apiUrl}/config/${id}`, config);
  }

  getStreamUrl(id: string): string {
    return `${this.apiUrl}/stream/${id}`;
  }
}
