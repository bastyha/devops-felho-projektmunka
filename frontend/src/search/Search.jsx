import Searchbar from './SearchBar';
import { searchForDiaries } from '../rest/diary';
import { searchForPosts } from '../rest/post';
import { searchForForums } from '../rest/forum';
import { SEARCH_TYPES } from '../constants';
import { useEffect, useState } from 'react';
import { createSearchParams, useNavigate } from 'react-router';
import { useLoaderData, useSearchParams } from 'react-router';
import SearchResults from './SearchResults';
import { searchForChallenges } from '../rest/challenge';

function Search() {
  const navigate = useNavigate();
  const { splat } = useLoaderData();
  const [searchParams, _] = useSearchParams();
  const [searchResults, setSearchResults] = useState(null);
  const splatGood = splat && Object.values(SEARCH_TYPES).includes(splat);

  useEffect(() => {
    search(
      splatGood ? splat : SEARCH_TYPES.FORUMS,
      searchParams.get('q') ?? ''
    );
  }, []);

  function search(searched, query) {
    navigate(
      {
        pathname: `/search/${searched}`,
        search: createSearchParams({ q: query }).toString(),
      },
      { replace: true }
    );
    (async () => {
      let res = null;
      switch (searched) {
        case SEARCH_TYPES.DIARIES:
          res = await searchForDiaries(query);
          break;
        case SEARCH_TYPES.POSTS:
          res = await searchForPosts(query);
          break;
        case SEARCH_TYPES.CHALLENGES:
          res = await searchForChallenges(query);
          break;
        default:
          res = await searchForForums(query);
          break;
      }
      setSearchResults(res);
    })();
  }
  return (
    <div className="search-page">
      <Searchbar
        search={search}
        defaultQuery={searchParams.get('q') ?? ''}
        defaultSearched={splatGood ? splat : SEARCH_TYPES.FORUMS}
      />
      <div className="search-results">
        <SearchResults searchResults={searchResults} splat={splat} />
      </div>
    </div>
  );
}

export default Search;
