'use client';
import { useState } from 'react';
import { EditorContent, useEditor } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import Image from '@tiptap/extension-image';
import { MediaInput } from './media-input';
import { mediaUrl } from '@/lib/media';

export function RichText({ name, value, onChange }: { name: string; value: string; onChange: (html: string) => void }) {
  const [showImage, setShowImage] = useState(false);
  const editor = useEditor({
    extensions: [StarterKit, Image],
    content: value || '',
    immediatelyRender: false,
    editorProps: { attributes: { class: 'form-control', style: 'min-height:220px;height:auto', 'data-richtext': name } },
    onUpdate: ({ editor: ed }) => onChange(ed.isEmpty ? '' : ed.getHTML()),
  });

  if (!editor) return <div className="form-control" style={{ minHeight: 220 }} />;

  const btn = (label: string, run: () => void, active = false) => (
    <button type="button" className={`btn btn-sm ${active ? 'btn-secondary' : 'btn-outline-secondary'}`} onClick={run} key={label}>{label}</button>
  );
  const chain = () => editor.chain().focus();

  function addLink() {
    const prev = editor?.getAttributes('link').href as string | undefined;
    const url = window.prompt('URL tautan (kosongkan untuk menghapus)', prev ?? 'https://');
    if (url === null) return;
    if (url === '') chain().unsetLink().run();
    else chain().extendMarkRange('link').setLink({ href: url }).run();
  }

  return (
    <div>
      <div className="d-flex flex-wrap gap-1 mb-1">
        {btn('B', () => chain().toggleBold().run(), editor.isActive('bold'))}
        {btn('I', () => chain().toggleItalic().run(), editor.isActive('italic'))}
        {btn('H2', () => chain().toggleHeading({ level: 2 }).run(), editor.isActive('heading', { level: 2 }))}
        {btn('H3', () => chain().toggleHeading({ level: 3 }).run(), editor.isActive('heading', { level: 3 }))}
        {btn('Daftar', () => chain().toggleBulletList().run(), editor.isActive('bulletList'))}
        {btn('Daftar bernomor', () => chain().toggleOrderedList().run(), editor.isActive('orderedList'))}
        {btn('Kutipan', () => chain().toggleBlockquote().run(), editor.isActive('blockquote'))}
        {btn('Tautan', addLink, editor.isActive('link'))}
        {btn('Sisipkan gambar', () => setShowImage((s) => !s), showImage)}
      </div>
      {showImage && (
        <div className="mb-2 p-2 border">
          <MediaInput
            accept="image/*"
            value={null}
            onChange={(url) => {
              const src = mediaUrl(url);
              if (src) chain().setImage({ src }).run();
              setShowImage(false);
            }}
          />
        </div>
      )}
      <EditorContent editor={editor} />
    </div>
  );
}
