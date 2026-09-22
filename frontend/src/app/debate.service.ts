import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { DebateRequest, Model } from './models';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class DebateService {
  private apiUrl = 'http://localhost:3000/api';

  constructor(private http: HttpClient) { }

  saveConfig(id: string, config: DebateRequest): Observable<any> {
    return this.http.post(`${this.apiUrl}/config/${id}`, config);
  }

  getStreamUrl(id: string): string {
    return `${this.apiUrl}/stream/${id}`;
  }

  getModels(baseUrl: string, apiKey: string): Observable<Model[]> {
    const params = new HttpParams()
      .set('baseUrl', baseUrl)
      .set('apiKey', apiKey);
    
    return this.http.get<Model[]>(`${this.apiUrl}/models`, { params });
  }
}
