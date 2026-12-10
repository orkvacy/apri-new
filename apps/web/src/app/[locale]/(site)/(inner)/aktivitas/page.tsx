import { directoryListPage } from "@/components/site/directory-pages";

const list = directoryListPage("activities");
export const generateMetadata = list.generateMetadata;
export default list.Page;
