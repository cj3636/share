import React from 'react';
import Header from './components/Header';
import UploadForm from './components/UploadForm';
import FileList from './components/FileList';
import Footer from './components/Footer';

function App() {
  return (
    <div className="bg-gray-900 text-white min-h-screen flex flex-col">
      <Header />
      <main className="flex-grow container mx-auto px-4 py-8">
        <UploadForm />
        <FileList />
      </main>
      <Footer />
    </div>
  );
}

export default App;
