import { createEmployeeAPI } from "@/api/employee";
import EmployeeFormV2 from "@/components/EmployeeFormV2";
import { Employee } from "@/employee/employee";
import { useRouter } from "next/router";
import { FunctionComponent } from "react";

const defaultEmployee: Employee = {
  id: "",
  name: "",
  phone: 0,
  department: "",
  post: "",
  salary: 0,
};

const AddEmployeeV2: FunctionComponent = () => {
  const router = useRouter();

  const createEmployee = (employee: Employee): Promise<void> => {
    return createEmployeeAPI(employee)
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

  return (
    <EmployeeFormV2
      defaultValue={defaultEmployee}
      onSubmitAPI={createEmployee}
      edit={false}
    />
  );
};

export default AddEmployeeV2;
