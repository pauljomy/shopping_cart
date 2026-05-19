import { Link } from "react-router-dom";

const Hero = () => {
  return (
    <div className="max-w-5xl mx-auto mt-22 pb-17 border-b border-stone-200">
      <div className="bg-white border border-gray-200 tracking-wider w-fit px-4 py-1 rounded-full uppercase text-xs text-blue-800">
        Learn · React Context API
      </div>
      <div className="mt-7 font-semibold text-[65px] leading-15 ">
        <span className="block">A tiny shop,</span>
        <span>built the right way.</span>
      </div>
      <div className="mt-6 text-gray-600">
        <span className="block"> ShopMate is a minimal storefront template for practicing global</span>
        <span className="block">state with Context API — auth, cart, and persistence — wired to</span>{" "}
        <span> a Go backend.</span>
      </div>
      <div className="flex items-center gap-5 mt-8 ">
        <Link
          to="/login"
          className="cursor-pointer px-6 py-2 bg-[#144BB7] text-white rounded-lg hover:bg-blue-700 transition-colors text-sm"
        >
          Get Started
        </Link>

        <div className=" text-gray-600 text-sm cursor-pointer">What's inside →</div>
      </div>
    </div>
  );
};

export default Hero;
