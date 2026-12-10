import { directoryListPage } from "@/components/site/directory-pages";

const list = directoryListPage("collaborations");
export const generateMetadata = list.generateMetadata;
export default list.Page;
