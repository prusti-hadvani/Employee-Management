import { Center, Spinner } from "@chakra-ui/react";
import { FunctionComponent } from "react";

const Loading: FunctionComponent = () => {
  return (
    <Center h="750px" w="1750px">
      <Spinner label="Loading..." size="xl" />
    </Center>
  );
};
export default Loading;
