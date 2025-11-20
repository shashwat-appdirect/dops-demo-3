import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import Hero from './components/Hero';
import SessionsSpeakers from './components/SessionsSpeakers';
import RegistrationForm from './components/RegistrationForm';
import Location from './components/Location';
import Footer from './components/Footer';
import AdminPanel from './components/AdminPanel';

function Home() {
  return (
    <div>
      <Hero />
      <SessionsSpeakers />
      <RegistrationForm />
      <Location />
      <Footer />
    </div>
  );
}

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/admin" element={<AdminPanel />} />
      </Routes>
    </Router>
  );
}

export default App;

