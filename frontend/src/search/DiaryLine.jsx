import { NavLink } from 'react-router';

function DiaryLine({ diary }) {
  return (
    <NavLink to={`/diaries/${diary.DiaryDetails.Id}`} className="search-line">
      {diary.DiaryDetails.Name}
    </NavLink>
  );
}

export default DiaryLine;
