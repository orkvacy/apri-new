import Image from "next/image";

type IProps = { src: string | null; alt: string; className?: string; height?: number };

/** Logo from settings (a /media/... or /assets/... path); text fallback when unset. */
export default function SiteLogo({ src, alt, className, height = 48 }: IProps) {
  if (!src) return <span className={className}>{alt}</span>;
  return (
    <Image
      className={className}
      src={src}
      alt={alt}
      width={160}
      height={height}
      unoptimized
      priority
      style={{ height: "auto", width: "auto", maxHeight: height }}
    />
  );
}
