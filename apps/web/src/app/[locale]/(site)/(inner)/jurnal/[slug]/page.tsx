import { directoryDetailPage } from "@/components/site/directory-pages";

const detail = directoryDetailPage("journals");
export const generateMetadata = detail.generateMetadata;
export default detail.Page;
