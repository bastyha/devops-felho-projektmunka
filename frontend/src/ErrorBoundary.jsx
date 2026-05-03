import { useNavigate } from 'react-router';

function ErrorBoundary() {
  const navigate = useNavigate();
  return (
    <div className="error-boundary">
      <h1 className="centered">
        An Error has ocured. Sorry for the inconvenience!
      </h1>
      <button type="button" onClick={() => navigate('/')}>
        Navigate back home
      </button>
    </div>
  );
}

export default ErrorBoundary;
