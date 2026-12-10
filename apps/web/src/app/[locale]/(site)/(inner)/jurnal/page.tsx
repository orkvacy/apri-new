import { directoryListPage } from "@/components/site/directory-pages";

const list = directoryListPage("journals");
export const generateMetadata = list.generateMetadata;
export default list.Page;
