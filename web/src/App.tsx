import { useEffect, useState } from 'react';
import { DiffView } from './components/DiffView';
import './App.css';

interface Conflict {
  FilePath: string;
  Variable: string;
  BaseValue: string;
  CurrentValue: string;
  NewValue: string;
}

function App() {
  const [conflicts, setConflicts] = useState<Conflict[]>([]);
  const [currentConflictIndex, setCurrentConflictIndex] = useState(0);

  useEffect(() => {
    fetch('/api/conflicts')
      .then(res => res.json())
      .then(data => setConflicts(data))
      .catch(err => console.error("Failed to fetch conflicts", err));
  }, []);

  const handleResolve = (strategy: 'KEEP_USER' | 'OVERWRITE') => {
    const conflict = conflicts[currentConflictIndex];
    fetch('/api/resolve', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        file_path: conflict.FilePath,
        variable: conflict.Variable,
        strategy: strategy,
        reason: "User selection via GUI"
      })
    }).then(() => {
      if (currentConflictIndex < conflicts.length - 1) {
        setCurrentConflictIndex(currentConflictIndex + 1);
      } else {
        alert("All conflicts resolved!");
      }
    });
  };

  if (conflicts.length === 0) return <div>No conflicts detected.</div>;

  const currentConflict = conflicts[currentConflictIndex];

  return (
    <div className="App">
      <h1>Resolution Required</h1>
      <h3>File: {currentConflict.FilePath} (Variable: {currentConflict.Variable})</h3>
      <DiffView
        original={currentConflict.CurrentValue} // My version (Left usually) or Base? Monaco uses original=Left, modified=Right. 
        // Usually "Original" = Base/Template, "Modified" = User's current? 
        // Or "Original" = Current User, "Modified" = Incoming Template?
        // Let's assume Left=Current (User), Right=Incoming (Template/NewValue).
        // Wait, Monaco DiffEditor `original` is usually the "before" state and `modified` is the "after".
        // Here we are comparing Current vs New.
        modified={currentConflict.NewValue}
        onResolve={handleResolve}
      />
    </div>
  );
}

export default App;
