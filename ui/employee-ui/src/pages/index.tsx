import { deleteEmployeeAPI, getEmployeesAPI } from "@/api/employee";
import EmployeeTable from "@/components/EmployeeTable";
import Loading from "@/components/Loading";
import { ExternalLinkIcon } from "@chakra-ui/icons";
import { Alert, AlertIcon, Link } from "@chakra-ui/react";
import NextLink from "next/link";
import { Fragment, FunctionComponent, useEffect, useState } from "react";
import { Employee } from "../employee/employee";

type EmployeesStateChange =
  | {
      eventType: "create" | "update";
      employee: Employee;
    }
  | {
      eventType: "delete";
      employeeID: string;
    };

function applyEmployeesStateChange(
  existing: Employee[],
  change: EmployeesStateChange
): Employee[] {
  if (change.eventType === "create") {
    return [...existing, change.employee];
  }

  if (change.eventType === "update") {
    return existing.map((employee) => {
      if (employee.id === change.employee.id) {
        return (employee = change.employee);
      } else {
        return employee;
      }
    });
  }

  if (change.eventType === "delete") {
    return existing.filter((employee) => employee.id !== change.employeeID);
  }

  return existing;
}

interface EmployeeState {
  isLoading: boolean;
  employees: Employee[];
  errors: string[];
}

const EmployeeListPage: FunctionComponent = () => {
  const [employeeState, setEmployeeState] = useState<EmployeeState>({
    isLoading: false,
    employees: [],
    errors: [],
  });

  const getEmployees = () => {
    setEmployeeState({
      ...employeeState,
      isLoading: true,
    });

    getEmployeesAPI()
      .then((employees) => {
        setEmployeeState({
          employees: employees,
          errors: [],
          isLoading: false,
        });
      })
      .catch((error) => {
        if (error.response && error.response.data?.messages) {
          setEmployeeState({
            ...employeeState,
            errors: error.response.data?.messages,
          });
        } else {
          setEmployeeState({
            ...employeeState,
            errors: [error.message],
          });
        }
        setEmployeeState({
          ...employeeState,
          isLoading: false,
        });
      });
  };

  const handleDelete = (id: string): Promise<void> => {
    return deleteEmployeeAPI(id)
      .then(() => {
        getEmployees();
      })
      .catch((error) => {
        if (error.response && error.response.data?.messages) {
          setEmployeeState({
            ...employeeState,
            errors: error.response.data?.messages,
          });
        } else {
          setEmployeeState({ ...employeeState, errors: [error.message] });
        }
      });
  };

  useEffect(() => {
    getEmployees();

    const ws = new WebSocket("ws://localhost:9000/api/ws");
    ws.onopen = () => console.log("ws open");

    ws.onmessage = (e) => {
      const change: EmployeesStateChange = JSON.parse(e.data);

      setEmployeeState((state) => {
        const newEmployees = applyEmployeesStateChange(state.employees, change);
        return { ...state, employees: newEmployees };
      });
    };

    ws.onclose = (e) => console.log("ws close", e.code);

    ws.onerror = (e) => console.log("ws error", e);

    return () => console.log("closing websocket connection:", ws.close());
  }, []);

  if (employeeState.isLoading) {
    return <Loading />;
  }

  return (
    <Fragment>
      {employeeState.errors.length != 0 && (
        <Alert status="error">
          <AlertIcon />
          &nbsp;&nbsp;&nbsp;
          <ul>
            {employeeState.errors.map((error, idx) => (
              <li key={idx}>{error}</li>
            ))}
          </ul>
        </Alert>
      )}
      <Link as={NextLink} href="/addEmployee">
        Add Employee
        <ExternalLinkIcon mx="2px" />
      </Link>
      <Link as={NextLink} href="/addEmployeeV2">
        Add Employee V2
        <ExternalLinkIcon mx="2px" />
      </Link>
      <EmployeeTable
        employees={employeeState.employees}
        handleDelete={handleDelete}
      />
    </Fragment>
  );
};
export default EmployeeListPage;
