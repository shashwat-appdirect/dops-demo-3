import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import AdminLogin from './AdminLogin';

export default function Footer() {
  const [showLogin, setShowLogin] = useState(false);
  const navigate = useNavigate();

  const handleLoginSuccess = () => {
    setShowLogin(false);
    navigate('/admin');
  };

  return (
    <>
      <footer className="bg-gray-900 text-white py-8">
        <div className="container mx-auto px-4">
          <div className="flex flex-col md:flex-row justify-between items-center gap-4">
            <div className="text-center md:text-left">
              <div className="text-xl font-bold mb-2">AppDirect India AI Workshop</div>
              <div className="text-gray-400">© 2024 AppDirect. All rights reserved.</div>
            </div>
            <button
              onClick={() => setShowLogin(true)}
              className="px-6 py-2 bg-purple-600 hover:bg-purple-700 rounded-lg font-semibold transition-colors duration-200"
            >
              Admin Login
            </button>
          </div>
        </div>
      </footer>

      {showLogin && (
        <AdminLogin
          onClose={() => setShowLogin(false)}
          onSuccess={handleLoginSuccess}
        />
      )}
    </>
  );
}

