import { NavLink } from 'react-router';
import { SEARCH_TYPES } from '../constants';
import DiaryLine from './DiaryLine';
import ForumLine from './ForumLine';
import PostLine from './PostLine';
import ChallengeLine from './ChallengeLine';
import ForumDetails from '../forum/ForumDetails';

function SearchResults({ splat, searchResults }) {
  if (!searchResults || searchResults.length <= 0) {
    return <h1>No results found</h1>;
  }

  if (splat == SEARCH_TYPES.DIARIES && 'DiaryDetails' in searchResults[0]) {
    return searchResults.map((item) => (
      <DiaryLine key={item.DiaryDetails?.Id} diary={item} />
    ));
  }

  if (splat == SEARCH_TYPES.POSTS && 'Post' in searchResults[0]) {
    return searchResults.map((item) => (
      <PostLine key={item.Post.Id} post={item} />
    ));
  }

  if (splat == SEARCH_TYPES.CHALLENGES && 'Id' in searchResults[0]) {
    return searchResults.map((item) => (
      <ChallengeLine key={item.Id} challenge={item} />
    ));
  }

  if (splat == SEARCH_TYPES.FORUMS && 'ForumDetails' in searchResults[0]) {
    return searchResults.map((item) => (
      <ForumLine key={item.ForumDetails.Id} forum={item} />
    ));
  }
  return <h1>No results found</h1>;
}

export default SearchResults;
