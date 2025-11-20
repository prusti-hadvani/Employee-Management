import { Employee, employeeSchema } from "@/employee/employee";
import {
  Alert,
  AlertIcon,
  Button,
  FormControl,
  FormLabel,
  Input,
  Text,
} from "@chakra-ui/react";
import { superstructResolver } from "@hookform/resolvers/superstruct";
import { FunctionComponent, useState } from "react";
import { useForm } from "react-hook-form";

export interface EmployeeFormPropsV2 {
  onSubmitAPI: (employee: Employee) => Promise<void>;
  defaultValue: Employee;
  edit: boolean;
}

const EmployeeFormV2: FunctionComponent<EmployeeFormPropsV2> = ({
  onSubmitAPI,
  defaultValue: initial,
  edit,
}) => {
  const { register, formState, handleSubmit } = useForm<Employee>({
    defaultValues: initial,
    resolver: superstructResolver(employeeSchema),
  });
  const { errors } = formState;
  const [errorsAPI, setErrorsAPI] = useState<string[]>([]);

  function onSubmit(data: Employee) {
    onSubmitAPI(data)
      .then(() => setErrorsAPI([]))
      .catch((error) => setErrorsAPI(error.messages));
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      {errorsAPI.length != 0 && (
        <Alert status="error">
          <AlertIcon />
          &nbsp;&nbsp;&nbsp;
          <ul>
            {errorsAPI.map((error, idx) => (
              <li key={idx}>{error}</li>
            ))}
          </ul>
        </Alert>
      )}
      <FormControl>
        <FormLabel>Employee Id</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Id"
          id="id"
          {...register("id", { required: true, disabled: edit })}
        />
        <Text fontSize="15" color="red">
          {errors.id?.message}
        </Text>

        <FormLabel>Employee Name</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Name"
          id="name"
          {...register("name", { required: true })}
        />
        <Text fontSize="15" color="red">
          {errors.name?.message}
        </Text>

        <FormLabel>Employee Phone number</FormLabel>
        <Input
          type="number"
          placeholder="Enter Employee Phone number"
          id="phone"
          {...register("phone", {
            required: true,
            valueAsNumber: true,
          })}
        />
        <Text fontSize="15" color="red">
          {errors.phone?.message}
        </Text>

        <FormLabel>Employee Department</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Department"
          id="department"
          {...register("department", { required: true })}
        />
        <Text fontSize="15" color="red">
          {errors.department?.message}
        </Text>

        <FormLabel>Employee Position</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Position"
          id="post"
          {...register("post", { required: true })}
        />
        <Text fontSize="15" color="red">
          {errors.post?.message}
        </Text>

        <FormLabel>Employee Salary</FormLabel>
        <Input
          type="number"
          placeholder="Enter Employee Salary"
          id="salary"
          {...register("salary", { required: true, valueAsNumber: true })}
        />
        <Text fontSize="15" color="red">
          {errors.salary?.message}
        </Text>

        <Button colorScheme="black" variant="outline" type="submit">
          Submit
        </Button>
      </FormControl>
    </form>
  );
};

export default EmployeeFormV2;
