import { newInstance } from './rest';

const diaries = newInstance('/diaries');

async function getDiary(id) {
  return (await diaries.get(`/${id}`)).data;
}

async function getDiaryPosts(id) {
  return (await diaries.get(`/${id}/posts`)).data;
}

async function createDiaryPost(diaryId, formData) {
  diaries.post(`/${diaryId}/posts/add`, formData);
}
async function createDiary(formData) {
  return (await diaries.post(``, formData)).data;
}

async function deleteDiary(id) {
  await diaries.delete(`/${id}/delete`);
}

async function changeDiary(id, formData) {
  await diaries.post(`/${id}/change`, formData);
}

async function searchForDiaries(searchTerm) {
  return (await diaries.get('/search', { params: { q: searchTerm } })).data;
}

export {
  getDiary,
  getDiaryPosts,
  createDiaryPost,
  createDiary,
  deleteDiary,
  changeDiary,
  searchForDiaries,
};
