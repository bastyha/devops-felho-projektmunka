import { Button, IconButton } from '@mui/material';
import AddIcon from '@mui/icons-material/Add';

function ListContainer({ children, title, onClick, onMore }) {
  return (
    <div className="list-container">
      <div className="list-container-title">
        <h1>{title}</h1>
        {onClick && (
          <button className="icon" onClick={onClick}>
            <AddIcon viewBox="5 5 14 14" />
          </button>
        )}
      </div>
      {children}
      {onMore && (
        <div className="more-button">
          <button onClick={onMore}>More</button>
        </div>
      )}
    </div>
  );
}

export default ListContainer;
