import React, { useState, useEffect } from 'react';

function FileList() {
  const [files, setFiles] = useState([]);
  const [error, setError] = useState(null);

  useEffect(() => {
    // This is a placeholder for where you would fetch the file list from your backend.
    // Since the current Go backend doesn't have an API endpoint to list files,
    // I'll simulate a fetch with some dummy data.
    const fetchFiles = async () => {
      try {
        // In a real application, you would make a fetch call like:
        // const response = await fetch('/api/files');
        // const data = await response.json();
        // setFiles(data);

        // For now, using dummy data:
        const dummyFiles = [
          { id: 1, name: 'example-document.pdf', size: '1.2 MB', link: '#' },
          { id: 2, name: 'photo-of-a-cat.jpg', size: '800 KB', link: '#' },
          { id: 3, name: 'important-spreadsheet.xlsx', size: '450 KB', link: '#' },
        ];
        setFiles(dummyFiles);

      } catch (err) {
        setError('Failed to load files.');
        console.error(err);
      }
    };

    fetchFiles();
  }, []);

  if (error) {
    return <div className="text-red-400">{error}</div>;
  }

  return (
    <div className="bg-gray-800 p-6 rounded-lg shadow-lg">
      <h3 className="text-xl font-semibold mb-4">Available Files</h3>
      <div className="overflow-x-auto">
        <table className="min-w-full text-left">
          <thead className="bg-gray-700">
            <tr>
              <th className="p-3">Name</th>
              <th className="p-3">Size</th>
              <th className="p-3">Link</th>
            </tr>
          </thead>
          <tbody>
            {files.map(file => (
              <tr key={file.id} className="border-b border-gray-700 hover:bg-gray-600">
                <td className="p-3">{file.name}</td>
                <td className="p-3">{file.size}</td>
                <td className="p-3">
                  <a href={file.link} className="text-green-400 hover:text-green-300" download>Download</a>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default FileList;
