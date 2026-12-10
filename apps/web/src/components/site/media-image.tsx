import Image from "next/image";
import { mediaUrl } from "@/lib/media";

type IProps = {
  src: string | null | undefined;
  alt: string;
  width: number;
  height: number;
  className?: string;
  style?: React.CSSProperties;
};

/** next/image for API media (served via the /media rewrite), unoptimized so dev works without remote config. */
export default function MediaImage({ src, alt, width, height, className, style }: IProps) {
  const url = mediaUrl(src);
  if (!url) return null;
  return <Image src={url} alt={alt} width={width} height={height} className={className} style={{ height: "auto", ...style }} unoptimized />;
}
