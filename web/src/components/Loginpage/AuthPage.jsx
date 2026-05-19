import { useState } from "react";
import { Link } from "react-router-dom";

export default function AuthPage() {
  const [tab, setTab] = useState("signin"); // "signin" | "signup"
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  return (
    <div className="min-h-screen bg-gray-100 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-md w-full max-w-sm p-8">
        {/* Back */}
        <Link to={"/"} className="text-sm text-gray-500 mb-4 flex items-center gap-1">
          ← Back
        </Link>

        {/* Logo */}
        <div className="flex items-center gap-1 mb-6">
          <span className="text-blue-600 text-lg">◆</span>
          <span className="font-semibold text-gray-900">ShopMate</span>
        </div>

        {/* Heading */}
        <h1 className="text-2xl font-bold text-gray-900 mb-1">
          {tab === "signin" ? "Welcome back" : "Create your account"}
        </h1>
        <p className="text-sm text-gray-500 mb-6">
          {tab === "signin" ? "Sign in to continue to your shop." : "Sign up to start shopping in seconds."}
        </p>

        {/* Tab Toggle */}
        <div className="flex bg-gray-100 rounded-lg p-1 mb-6">
          <button
            onClick={() => setTab("signin")}
            className={`flex-1 py-2 text-sm font-medium rounded-md transition-all ${
              tab === "signin" ? "bg-white shadow text-gray-900" : "text-gray-500 hover:text-gray-700"
            }`}
          >
            Sign in
          </button>
          <button
            onClick={() => setTab("signup")}
            className={`flex-1 py-2 text-sm font-medium rounded-md transition-all ${
              tab === "signup" ? "bg-white shadow text-gray-900" : "text-gray-500 hover:text-gray-700"
            }`}
          >
            Sign up
          </button>
        </div>

        {/* Form Fields */}
        <div className="flex flex-col gap-4">
          {tab === "signup" && (
            <div>
              <label className="block text-sm text-gray-700 mb-1">Full name</label>
              <input
                type="text"
                placeholder="Jane Doe"
                className="w-full border border-gray-300 rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
          )}

          <div>
            <label className="block text-sm text-gray-700 mb-1">Email</label>
            <input
              type="email"
              defaultValue="demo@shopmate.dev"
              className="w-full border border-gray-200 rounded-lg px-3 py-2 text-sm bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <div>
            <label className="block text-sm text-gray-700 mb-1">Password</label>
            <input
              type="password"
              defaultValue="password"
              className="w-full border border-gray-200 rounded-lg px-3 py-2 text-sm bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            {tab === "signup" && <p className="text-xs text-gray-400 mt-1">At least 6 characters.</p>}
          </div>
        </div>

        {/* Submit Button */}
        <button className="w-full mt-6 bg-blue-600 hover:bg-blue-700 text-white text-sm font-medium py-2.5 rounded-lg transition-colors">
          {tab === "signin" ? "Sign in" : "Create account"}
        </button>

        {/* Switch link */}
        <p className="text-center text-sm text-gray-500 mt-4">
          {tab === "signin" ? (
            <>
              New to ShopMate?{" "}
              <button onClick={() => setTab("signup")} className="text-blue-600 font-medium hover:underline">
                Create an account
              </button>
            </>
          ) : (
            <>
              Already have an account?{" "}
              <button onClick={() => setTab("signin")} className="text-blue-600 font-medium hover:underline">
                Sign in
              </button>
            </>
          )}
        </p>
      </div>
    </div>
  );
}
