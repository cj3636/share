import React from 'react';

export default function FAQ({ config }) {
  return (
    <details className="bg-gray-800/60 border border-gray-700 rounded-lg p-6">
      <summary className="cursor-pointer text-lg">Click here for FAQ</summary>
      <div className="mt-4 space-y-4 text-gray-200">
        <div>
          <h3 className="font-semibold">Are the files encrypted?</h3>
          <p>No. Any file you share is available publicly, without encryption, using the unique URL. If you need end-to-end encryption try <a className="text-green-400 hover:text-green-300" href="https://send.firefox.com/" target="_blank" rel="noreferrer">send.firefox.com</a>.</p>
        </div>
        <div>
          <h3 className="font-semibold">How long will my file be available?</h3>
          <p>Any file you share will be deleted after a time based on the file size. The time to deletion is scaled so that a 1 GB file will be deleted after {config?.minutesPerGigabyte} minutes.</p>
        </div>
        <div>
          <h3 className="font-semibold">Can I share a file using the terminal?</h3>
          <p>Yes. If you are familiar with <code>curl</code> you can upload and download content.</p>
          <p className="mb-1"><strong>Upload a file</strong></p>
          <pre className="bg-gray-900 p-3 rounded overflow-auto"><code>$ curl -L --progress-bar --upload-file test.txt {config?.publicURL}
{config?.publicURL}/patient-gecko/test.txt</code></pre>
          <p>Shortcut for bash/zsh:</p>
          <pre className="bg-gray-900 p-3 rounded overflow-auto"><code>{`alias share='f() { curl --progress-bar --upload-file "$1" ${config?.publicURL} | tee /dev/null; echo };f'`}</code></pre>
          <p className="mb-1"><strong>Download a file</strong></p>
          <pre className="bg-gray-900 p-3 rounded overflow-auto"><code>$ curl {config?.publicURL}/patient-gecko/test.txt</code></pre>
          <p>or</p>
          <pre className="bg-gray-900 p-3 rounded overflow-auto"><code>$ wget --content-disposition {config?.publicURL}/patient-gecko</code></pre>
        </div>
      </div>
    </details>
  );
}
