import { directoryDetailPage } from "@/components/site/directory-pages";

const detail = directoryDetailPage("activities");
export const generateMetadata = detail.generateMetadata;
export default detail.Page;
