import { getEmployeeAPI, updateEmployeeAPI } from "@/api/employee";
import EmployeeFormV2 from "@/components/EmployeeFormV2";
import Loading from "@/components/Loading";
import { Employee } from "@/employee/employee";
import { Alert, AlertIcon } from "@chakra-ui/react";
import { useRouter } from "next/router";
import { FunctionComponent, useEffect, useState } from "react";

interface EmployeeState {
  employee: Employee;
  errors: string[];
  isLoading: boolean;
}

const UpdateEmployeePage: FunctionComponent = () => {
  const router = useRouter();
  const { isReady, query } = router;
  const id = query.id as string;

  const [employeeState, setEmployeeState] = useState<EmployeeState>({
    employee: {
      id: "",
      name: "",
      phone: 0,
      department: "",
      post: "",
      salary: 0,
    },
    errors: [],
    isLoading: false,
  });

  const updateEmployee = (employee: Employee): Promise<void> => {
    return updateEmployeeAPI(employee, id)
      .then(() => router.push("/"))
      .then(() => {})
      .catch((error) => {
        if (error.response && error.response.data?.messages) {
          throw {
            messages: error.response.data.messages,
          };
        } else {
          throw error;
        }
      });
  };

  const readEmployee = () => {
    setEmployeeState({ ...employeeState, isLoading: true });

    getEmployeeAPI(id)
      .then((employee) => {
        setEmployeeState({
          ...employeeState,
          employee: employee,
          errors: [],
          isLoading: false,
        });
      })
      .catch((error) => {
        if (error.response && error.response.data?.messages) {
          setEmployeeState({
            ...employeeState,
            errors: error.response.data.messages,
            isLoading: false,
          });
        } else {
          setEmployeeState({
            ...employeeState,
            errors: [error.message],
            isLoading: false,
          });
        }
      });
  };

  useEffect(() => {
    if (id !== undefined) {
      readEmployee();
    }
  }, [id]);

  if (!isReady || employeeState.isLoading) {
    return <Loading />;
  }

  if (employeeState.errors.length > 0) {
    return (
      <Alert status="error">
        <AlertIcon />
        &nbsp;&nbsp;&nbsp;
        <ul>
          {employeeState.errors.map((error, idx) => (
            <li key={idx}>{error}</li>
          ))}
        </ul>
      </Alert>
    );
  }

  return (
    <EmployeeFormV2
      onSubmitAPI={updateEmployee}
      defaultValue={employeeState.employee}
      edit={true}
    />
  );
};
export default UpdateEmployeePage;
