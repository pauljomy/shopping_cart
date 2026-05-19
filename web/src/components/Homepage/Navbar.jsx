import logo from "@/assets/img/logo.svg";
import { ShoppingCart } from "lucide-react";
import { Link } from "react-router-dom";

const Navbar = () => {
  return (
    <nav className="border-b border-stone-300">
      <div className="max-w-5xl flex items-center justify-between mx-auto py-4 ">
        <div className="flex gap-2 items-center  font-bold">
          <img src={logo} alt="logo" className="size-7" />
          <span>Shop Mate</span>
        </div>
        <div className="flex gap-3 items-center cursor-pointer text-sm">
          <Link to="/login" className="underline text-gray-600 hover:text-gray-800">
            Sign In
          </Link>
          <div className="size-10 bg-white rounded-lg flex items-center justify-center border border-gray-200 hover:border-gray-500">
            <ShoppingCart size={18} />
          </div>
        </div>
      </div>
    </nav>
  );
};

export default Navbar;
