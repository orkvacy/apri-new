import Image from "next/image";
import { mediaUrl } from "@/lib/media";

type IProps = { src: string | null; alt: string; className?: string; height?: number };

/** Logo from settings (passed through mediaUrl: bare storage path, /media/..., /assets/... or http(s)); text fallback when unset. */
export default function SiteLogo({ src, alt, className, height = 48 }: IProps) {
  const url = mediaUrl(src);
  if (!url) return <span className={className}>{alt}</span>;
  return (
    <Image
      className={className}
      src={url}
      alt={alt}
      width={160}
      height={height}
      unoptimized
      priority
      style={{ height: "auto", width: "auto", maxHeight: height }}
    />
  );
}
