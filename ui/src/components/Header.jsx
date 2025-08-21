import React from 'react';

function Header() {
  return (
    <header className="bg-gray-900/70 backdrop-blur shadow border-b border-gray-800">
      <div className="container mx-auto px-4 py-4">
        <h1 className="text-2xl font-bold text-center">
          <a href="/" className="hover:text-green-400 transition-colors">Share a file</a>
        </h1>
      </div>
    </header>
  );
}

export default Header;
