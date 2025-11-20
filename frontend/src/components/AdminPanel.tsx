import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../services/api';
import AttendeeList from './AttendeeList';
import SpeakerCRUD from './SpeakerCRUD';
import SessionCRUD from './SessionCRUD';
import DesignationChart from './DesignationChart';

type Tab = 'attendees' | 'speakers' | 'sessions' | 'analytics';

export default function AdminPanel() {
  const [activeTab, setActiveTab] = useState<Tab>('attendees');
  const navigate = useNavigate();

  useEffect(() => {
    // Check if user is authenticated by trying to fetch attendees
    const checkAuth = async () => {
      try {
        await api.getAttendees();
      } catch (err) {
        navigate('/');
      }
    };
    checkAuth();
  }, [navigate]);

  const handleLogout = async () => {
    try {
      await api.adminLogout();
      navigate('/');
    } catch (err) {
      console.error('Logout failed:', err);
    }
  };

  return (
    <div className="min-h-screen bg-gray-100">
      <div className="bg-white shadow-md">
        <div className="container mx-auto px-4 py-4">
          <div className="flex justify-between items-center">
            <h1 className="text-2xl font-bold text-gray-800">Admin Panel</h1>
            <button
              onClick={handleLogout}
              className="px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition-colors"
            >
              Logout
            </button>
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-8">
        {/* Tabs */}
        <div className="bg-white rounded-lg shadow-md mb-6">
          <div className="flex border-b border-gray-200">
            {(['attendees', 'speakers', 'sessions', 'analytics'] as Tab[]).map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`px-6 py-4 font-semibold text-sm uppercase tracking-wider transition-colors ${
                  activeTab === tab
                    ? 'text-purple-600 border-b-2 border-purple-600'
                    : 'text-gray-600 hover:text-gray-800'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>
        </div>

        {/* Tab Content */}
        <div className="bg-white rounded-lg shadow-md p-6">
          {activeTab === 'attendees' && <AttendeeList />}
          {activeTab === 'speakers' && <SpeakerCRUD />}
          {activeTab === 'sessions' && <SessionCRUD />}
          {activeTab === 'analytics' && <DesignationChart />}
        </div>
      </div>
    </div>
  );
}

