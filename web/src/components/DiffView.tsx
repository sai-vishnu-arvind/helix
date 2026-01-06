import React from 'react';
import { DiffEditor } from '@monaco-editor/react';

interface DiffViewProps {
  original: string;
  modified: string;
  onResolve: (strategy: 'KEEP_USER' | 'OVERWRITE') => void;
}

export const DiffView: React.FC<DiffViewProps> = ({ original, modified, onResolve }) => {
  return (
    <div className="diff-container" style={{ height: '80vh', width: '100%' }}>
      <div className="controls" style={{ marginBottom: '10px' }}>
        <button onClick={() => onResolve('KEEP_USER')}>Keep My Version</button>
        <button onClick={() => onResolve('OVERWRITE')}>Accept Template Update</button>
      </div>
      <DiffEditor
        height="100%"
        original={original}
        modified={modified}
        language="yaml" // Dynamic based on file extension ideally
        options={{
          readOnly: true,
          renderSideBySide: true,
        }}
      />
    </div>
  );
};

