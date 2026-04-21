# Videos

Videos that are embedded on Endeavor pages are **hosted on YouTube** (usually unlisted) and played via standard embeds in our HTML templates.

`youtube-upload-metadata.yaml` records each clip we care about: local source file, titles and descriptions for uploads and accessibility, the public URL, and where it is wired into the app (for example, a doc template path).

We keep **MP4s** under `dev/cdn/videos/` (and paths listed in the YAML) as **archives**. If YouTube removes, blocks, or changes a video, we still have the master file and metadata to replace the embed or move hosting elsewhere.
