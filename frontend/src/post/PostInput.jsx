import { Button, TextField } from '@mui/material';
import CloudUploadIcon from '@mui/icons-material/CloudUpload';
import SendIcon from '@mui/icons-material/Send';
import FileInput from '../FileInput';

function PostInput({
  textRef,
  fileRef,
  className,
  hideSend,
  buttonClassName,
  defaultTextValue,
  defaultImageValue,
  setDeleteCurrentImage,
  inputClassName,
}) {
  return (
    <div className={`post-input ${className ?? ''}`}>
      <TextField
        variant="outlined"
        type="text"
        multiline
        className={`input ${inputClassName ?? ''}`}
        rows={4}
        name="TextContent"
        inputRef={textRef}
        defaultValue={defaultTextValue || ''}
      />
      <div className="buttons">
        <FileInput
          fileRef={fileRef}
          name="ImageContent"
          className={`forum-fileinput ${buttonClassName ?? ''}`}
          defaultImage={defaultImageValue}
          setDeleteCurrentImage={setDeleteCurrentImage}
        />
        {!hideSend && (
          <button className={`${buttonClassName ?? ''}`} type="submit">
            <SendIcon />
          </button>
        )}
      </div>
    </div>
  );
}

export default PostInput;
