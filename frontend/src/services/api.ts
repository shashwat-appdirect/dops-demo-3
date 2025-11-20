// Use relative URL when using Vite proxy (same origin), or absolute URL for direct connection
const API_URL = import.meta.env.VITE_API_URL || '';

export interface Attendee {
  id: string;
  name: string;
  email: string;
  designation: string;
  registeredAt: string;
}

export interface Speaker {
  id: string;
  name: string;
  bio: string;
  imageUrl: string;
  linkedIn?: string;
  linkedInUrl?: string; // Support both formats for backward compatibility
  twitter?: string;
  createdAt: string;
  updatedAt: string;
}

export interface Session {
  id: string;
  title: string;
  description: string;
  time: string;
  speakerId: string;
  speakerIds?: string[]; // Support both formats for backward compatibility
  speaker?: Speaker;
  createdAt: string;
  updatedAt: string;
}

export interface AttendeeStats {
  designation: string;
  count: number;
}

async function fetchAPI<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Request failed' }));
    throw new Error(error.error || 'Request failed');
  }

  return response.json();
}

export const api = {
  // Public APIs
  getSessions: async () => {
    const [sessions, speakers] = await Promise.all([
      fetchAPI<Session[]>('/api/sessions'),
      fetchAPI<Speaker[]>('/api/speakers'),
    ]);
    
    // Create a speaker map for quick lookup
    const speakerMap = new Map(speakers.map(s => [s.id, s]));
    
    // Normalize speakerIds array to speakerId string and attach speaker data
    return sessions.map(session => {
      let speakerId = session.speakerId;
      
      // Handle speakerIds array format
      if (!speakerId && session.speakerIds && session.speakerIds.length > 0) {
        speakerId = session.speakerIds[0];
      }
      
      // Attach speaker data if available
      const speaker = speakerId ? speakerMap.get(speakerId) : undefined;
      
      return {
        ...session,
        speakerId: speakerId || '',
        speaker: speaker || session.speaker,
      };
    });
  },
  getSpeakers: async () => {
    const speakers = await fetchAPI<Speaker[]>('/api/speakers');
    // Normalize linkedInUrl to linkedIn for backward compatibility
    return speakers.map(speaker => {
      if (!speaker.linkedIn && speaker.linkedInUrl) {
        return { ...speaker, linkedIn: speaker.linkedInUrl };
      }
      return speaker;
    });
  },
  getAttendeeCount: () => fetchAPI<{ count: number }>('/api/attendees/count'),
  register: (data: { name: string; email: string; designation: string }) =>
    fetchAPI<Attendee>('/api/register', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  // Admin APIs
  adminLogin: (password: string) =>
    fetchAPI<{ message: string }>('/api/admin/login', {
      method: 'POST',
      body: JSON.stringify({ password }),
    }),

  adminLogout: () =>
    fetchAPI<{ message: string }>('/api/admin/logout', {
      method: 'POST',
    }),

  getAttendees: () => fetchAPI<Attendee[]>('/api/admin/attendees'),
  getAttendee: (id: string) => fetchAPI<Attendee>(`/api/admin/attendees/${id}`),
  getAttendeeStats: () => fetchAPI<AttendeeStats[]>('/api/admin/attendees/stats'),

  getSpeakersAdmin: async () => {
    const speakers = await fetchAPI<Speaker[]>('/api/admin/speakers');
    // Normalize linkedInUrl to linkedIn for backward compatibility
    return speakers.map(speaker => {
      if (!speaker.linkedIn && speaker.linkedInUrl) {
        return { ...speaker, linkedIn: speaker.linkedInUrl };
      }
      return speaker;
    });
  },
  createSpeaker: (data: Omit<Speaker, 'id' | 'createdAt' | 'updatedAt'>) =>
    fetchAPI<Speaker>('/api/admin/speakers', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  updateSpeaker: (id: string, data: Partial<Speaker>) =>
    fetchAPI<Speaker>(`/api/admin/speakers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  deleteSpeaker: (id: string) =>
    fetchAPI<{ message: string }>(`/api/admin/speakers/${id}`, {
      method: 'DELETE',
    }),

  getSessionsAdmin: async () => {
    const [sessions, speakers] = await Promise.all([
      fetchAPI<Session[]>('/api/admin/sessions'),
      fetchAPI<Speaker[]>('/api/admin/speakers'),
    ]);
    
    // Create a speaker map for quick lookup
    const speakerMap = new Map(speakers.map(s => [s.id, s]));
    
    // Normalize speakerIds array to speakerId string and attach speaker data
    return sessions.map(session => {
      let speakerId = session.speakerId;
      
      // Handle speakerIds array format
      if (!speakerId && session.speakerIds && session.speakerIds.length > 0) {
        speakerId = session.speakerIds[0];
      }
      
      // Attach speaker data if available
      const speaker = speakerId ? speakerMap.get(speakerId) : undefined;
      
      return {
        ...session,
        speakerId: speakerId || '',
        speaker: speaker || session.speaker,
      };
    });
  },
  createSession: (data: Omit<Session, 'id' | 'createdAt' | 'updatedAt' | 'speaker'>) =>
    fetchAPI<Session>('/api/admin/sessions', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  updateSession: (id: string, data: Partial<Session>) =>
    fetchAPI<Session>(`/api/admin/sessions/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  deleteSession: (id: string) =>
    fetchAPI<{ message: string }>(`/api/admin/sessions/${id}`, {
      method: 'DELETE',
    }),
};

