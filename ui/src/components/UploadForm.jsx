import React, { useState, useCallback } from 'react';
import { useDropzone } from 'react-dropzone';

function UploadForm() {
  const [files, setFiles] = useState([]);

  const onDrop = useCallback(acceptedFiles => {
    setFiles(prevFiles => [...prevFiles, ...acceptedFiles]);
  }, []);

  const { getRootProps, getInputProps, isDragActive } = useDropzone({ onDrop });

  const handleUpload = async () => {
    if (files.length === 0) {
      alert('Please select a file to upload.');
      return;
    }

    const formData = new FormData();
    files.forEach(file => {
        formData.append('file', file);
    });

    try {
      const response = await fetch('/upload', {
        method: 'POST',
        body: formData,
      });

      if (response.ok) {
        alert('File uploaded successfully!');
        setFiles([]);
        // Optionally, refresh the file list
      } else {
        const errorText = await response.text();
        alert(`Upload failed: ${errorText}`);
      }
    } catch (error) {
      console.error('Error uploading file:', error);
      alert('An error occurred while uploading the file.');
    }
  };

  return (
    <div className="bg-gray-800 p-6 rounded-lg shadow-lg mb-8">
      <div {...getRootProps()} className={`border-2 border-dashed border-gray-500 rounded-lg p-8 text-center cursor-pointer hover:border-gray-400 ${isDragActive ? 'border-green-500 bg-gray-700' : ''}`}>
        <input {...getInputProps()} />
        {
          isDragActive ?
            <p className="text-green-400">Drop the files here ...</p> :
            <p>Drag 'n' drop some files here, or click to select files</p>
        }
      </div>
      {files.length > 0 && (
        <div className="mt-4">
          <h4 className="font-semibold mb-2">Selected files:</h4>
          <ul className="list-disc list-inside">
            {files.map((file, i) => (
              <li key={i}>{file.name} - {Math.round(file.size / 1024)} KB</li>
            ))}
          </ul>
        </div>
      )}
      <div className="mt-6 text-center">
        <button onClick={handleUpload} className="bg-green-600 hover:bg-green-700 text-white font-bold py-2 px-6 rounded-lg transition-colors duration-300">
          Upload
        </button>
      </div>
    </div>
  );
}

export default UploadForm;
