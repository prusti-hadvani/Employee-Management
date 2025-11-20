import { Employee } from "@/employee/employee";
import {
  AlertDialog,
  AlertDialogBody,
  AlertDialogCloseButton,
  AlertDialogContent,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogOverlay,
  Button,
} from "@chakra-ui/react";
import { FunctionComponent, RefObject } from "react";

export interface DialogProps {
  employee: Employee;
  cancelRef: RefObject<HTMLButtonElement>;
  onClose: () => void;
  isOpen: boolean;
  handleDelete: (id: string) => void;
}

const DeleteAlertDialog: FunctionComponent<DialogProps> = ({
  employee,
  cancelRef,
  onClose,
  isOpen,
  handleDelete,
}) => {
  return (
    <AlertDialog
      motionPreset="slideInBottom"
      leastDestructiveRef={cancelRef}
      onClose={onClose}
      isOpen={isOpen}
    >
      <AlertDialogOverlay />

      <AlertDialogContent>
        <AlertDialogHeader>Delete employee?</AlertDialogHeader>
        <AlertDialogCloseButton />
        <AlertDialogBody>
          Are you sure? you want to delete employee {employee.id}
          ..?
        </AlertDialogBody>
        <AlertDialogFooter>
          <Button ref={cancelRef} onClick={onClose}>
            Cancel
          </Button>
          <Button
            colorScheme="red"
            ml={3}
            onClick={() => handleDelete(employee.id)}
          >
            Delete
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
};
export default DeleteAlertDialog;
