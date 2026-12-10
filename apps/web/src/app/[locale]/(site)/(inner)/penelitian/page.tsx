import { directoryListPage } from "@/components/site/directory-pages";

const list = directoryListPage("researches");
export const generateMetadata = list.generateMetadata;
export default list.Page;
