import { directoryListPage } from "@/components/site/directory-pages";

const list = directoryListPage("members");
export const generateMetadata = list.generateMetadata;
export default list.Page;
