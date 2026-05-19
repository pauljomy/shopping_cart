import Homepage from "./components/Homepage/Homepage";
import AuthPage from "./components/Loginpage/AuthPage";
import { Routes, Route } from "react-router-dom";

const App = () => {
  return (
    <main>
      <Routes>
        <Route path="/" element={<Homepage />} />
        <Route path="/login" element={<AuthPage />} />
      </Routes>
    </main>
  );
};

export default App;
