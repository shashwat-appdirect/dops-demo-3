import { useEffect, useState } from 'react';
import { api, Session } from '../services/api';

export default function SessionsSpeakers() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    loadSessions();
  }, []);

  const loadSessions = async () => {
    try {
      setLoading(true);
      const data = await api.getSessions();
      setSessions(data);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load sessions');
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <section id="sessions" className="py-20 bg-gray-50">
        <div className="container mx-auto px-4">
          <h2 className="text-4xl font-bold text-center mb-12 text-gray-800">Sessions & Speakers</h2>
          <div className="text-center text-gray-600">Loading sessions...</div>
        </div>
      </section>
    );
  }

  if (error) {
    return (
      <section id="sessions" className="py-20 bg-gray-50">
        <div className="container mx-auto px-4">
          <h2 className="text-4xl font-bold text-center mb-12 text-gray-800">Sessions & Speakers</h2>
          <div className="text-center text-red-600">Error: {error}</div>
        </div>
      </section>
    );
  }

  return (
    <section id="sessions" className="py-20 bg-gray-50">
      <div className="container mx-auto px-4">
        <h2 className="text-4xl font-bold text-center mb-12 text-gray-800">Sessions & Speakers</h2>
        
        {sessions.length === 0 ? (
          <div className="text-center text-gray-600 py-12">
            No sessions scheduled yet. Check back soon!
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {sessions.map((session) => (
              <div
                key={session.id}
                className="bg-white rounded-xl shadow-lg overflow-hidden hover:shadow-2xl transition-all duration-300 transform hover:-translate-y-2"
              >
                <div className="p-6">
                  <div className="text-sm text-purple-600 font-semibold mb-2">{session.time}</div>
                  <h3 className="text-2xl font-bold text-gray-800 mb-3">{session.title}</h3>
                  <p className="text-gray-600 mb-4 line-clamp-3">{session.description}</p>
                  
                  {session.speaker && (
                    <div className="flex items-center gap-4 pt-4 border-t border-gray-200">
                      {session.speaker.imageUrl && (
                        <img
                          src={session.speaker.imageUrl}
                          alt={session.speaker.name}
                          className="w-16 h-16 rounded-full object-cover"
                        />
                      )}
                      <div>
                        <div className="font-semibold text-gray-800">{session.speaker.name}</div>
                        {session.speaker.bio && (
                          <div className="text-sm text-gray-600 line-clamp-2">{session.speaker.bio}</div>
                        )}
                      </div>
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}

