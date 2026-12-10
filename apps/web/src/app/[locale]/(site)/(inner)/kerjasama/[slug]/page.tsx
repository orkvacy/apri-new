import { directoryDetailPage } from "@/components/site/directory-pages";

const detail = directoryDetailPage("collaborations");
export const generateMetadata = detail.generateMetadata;
export default detail.Page;
