import React from 'react';

function Footer() {
  return (
    <footer className="mt-12 text-center text-gray-400">
      <div className="flex justify-center mb-2">
        <img src="/static/logo47.png" alt="logo" className="w-16 h-16 opacity-80" />
      </div>
      <p>
        Made by <a className="text-green-400 hover:text-green-300" href="https://github.com/schollz" target="_blank" rel="noreferrer">schollz</a>,
        source on <a className="text-green-400 hover:text-green-300" href="https://github.com/schollz/share" target="_blank" rel="noreferrer">GitHub</a>.
        <a className="text-gray-300 hover:text-white ml-2" href="/static/terms.html">Terms of Use</a>.
      </p>
    </footer>
  );
}

export default Footer;
