import {
  Button,
  Link,
  Table,
  TableContainer,
  Tbody,
  Td,
  Th,
  Thead,
  Tr,
  useDisclosure,
} from "@chakra-ui/react";
import NextLink from "next/link";
import { FunctionComponent, useRef } from "react";
import { Employee } from "../employee/employee";
import DeleteAlertDialog from "./DeleteAlertDialog";

export interface EmployeeTableRowProps {
  employee: Employee;
  handleDelete: (id: string) => void;
}

const EmployeeTableRow: FunctionComponent<EmployeeTableRowProps> = ({
  employee,
  handleDelete,
}) => {
  const cancelRef = useRef<HTMLButtonElement>(null);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const id = employee.id;

  return (
    <Tr>
      <Td>{employee.id}</Td>
      <Td>{employee.name}</Td>
      <Td>{employee.phone}</Td>
      <Td>{employee.department}</Td>
      <Td>{employee.post}</Td>
      <Td isNumeric>{employee.salary}</Td>
      <Td>
        <Link as={NextLink} href={`/${id}`} color="teal">
          Update
        </Link>
        &nbsp;&nbsp;&nbsp;
        <Button onClick={onOpen} colorScheme="red">
          Delete
        </Button>
        <DeleteAlertDialog
          cancelRef={cancelRef}
          employee={employee}
          isOpen={isOpen}
          onClose={onClose}
          handleDelete={handleDelete}
        />
      </Td>
    </Tr>
  );
};

export interface EmployeeTableProps {
  employees: Employee[];
  handleDelete: (id: string) => void;
}

const EmployeeTable: FunctionComponent<EmployeeTableProps> = ({
  employees,
  handleDelete,
}) => {
  return (
    <TableContainer>
      <Table variant="striped" colorScheme="gray">
        <Thead>
          <Tr>
            <Th>Id</Th>
            <Th>Name</Th>
            <Th>Phone</Th>
            <Th>Department</Th>
            <Th>Post</Th>
            <Th isNumeric>Salary</Th>
            <Th>Action</Th>
          </Tr>
        </Thead>
        <Tbody>
          {employees.map((employee, idx) => {
            return (
              <EmployeeTableRow
                employee={employee}
                key={idx}
                handleDelete={handleDelete}
              />
            );
          })}
        </Tbody>
      </Table>
    </TableContainer>
  );
};

export default EmployeeTable;
