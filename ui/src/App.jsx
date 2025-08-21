import React from 'react';
import Header from './components/Header';
import UploadForm from './components/UploadForm';
import Footer from './components/Footer';
import FileDetails from './components/FileDetails';
import History from './components/History';
import FAQ from './components/FAQ';

function App({ config, page }) {
  const isDetail = Boolean(page?.name)
  return (
    <div className="bg-gray-900 text-white min-h-screen flex flex-col">
      <Header />
      <main className="flex-grow container mx-auto px-4 py-8 space-y-8">
        {isDetail ? (
          <FileDetails page={page} config={config} />
        ) : (
          <>
            {page?.error ? (
              <div className="bg-red-900/30 border border-red-700 text-red-200 px-4 py-2 rounded">{page.error}</div>
            ) : null}
            <UploadForm config={config} />
            <FAQ config={config} />
            <History />
          </>
        )}
      </main>
      <Footer />
    </div>
  );
}

export default App;
