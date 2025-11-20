import { Employee } from "@/employee/employee";
import {
  Alert,
  AlertIcon,
  Button,
  FormControl,
  FormLabel,
  Input,
  Text,
} from "@chakra-ui/react";
import { ChangeEvent, FormEvent, FunctionComponent, useState } from "react";

export interface EmployeeFormProps {
  onSubmit: (employee: Employee) => Promise<void>;
  employee: Employee;
}

const EmployeeForm: FunctionComponent<EmployeeFormProps> = ({
  onSubmit,
  employee,
}) => {
  const [formData, setFormData] = useState<Employee>(employee);
  const [errors, setErrors] = useState<string[]>([]);

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    if (e.target.name == "phone" || e.target.name == "salary") {
      if (Number.isNaN(e.target.valueAsNumber)) {
        setFormData({ ...formData, [e.target.name]: "" });
      } else {
        setFormData({ ...formData, [e.target.name]: e.target.valueAsNumber });
      }
    } else {
      setFormData({ ...formData, [e.target.name]: e.target.value });
    }
  };

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    onSubmit(formData)
      .then(() => setErrors([]))
      .catch((error) => setErrors(error.messages));
  };

  const isInvalidID = formData.id == "" || !formData.id.trim();
  const isInvalidName = formData.name == "" || !formData.name.trim();
  const isInvalidPhone = !formData.phone;

  return (
    <form onSubmit={handleSubmit}>
      {errors.length != 0 && (
        <Alert status="error">
          <AlertIcon />
          &nbsp;&nbsp;&nbsp;
          <ul>
            {errors.map((error, idx) => (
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
          name="id"
          id="id"
          onChange={handleChange}
          value={formData.id}
        />
        {isInvalidID && (
          <Text fontSize="15" color="red">
            *employee ID is required
          </Text>
        )}

        <FormLabel>Employee Name</FormLabel>
        <Input
          type="text"
          placeholder="Enter Emloyee Name"
          name="name"
          id="name"
          onChange={handleChange}
          value={formData.name}
        />
        {isInvalidName && (
          <Text fontSize="15" color="red">
            *employee name is required
          </Text>
        )}

        <FormLabel>Employee Phone number</FormLabel>
        <Input
          type="number"
          placeholder="Enter Employee Phone number"
          name="phone"
          id="phone"
          onChange={handleChange}
          value={formData.phone}
        />
        {isInvalidPhone && (
          <Text fontSize="15" color="red">
            *employe phone number is required
          </Text>
        )}

        <FormLabel>Employee Department</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Department"
          name="department"
          id="department"
          onChange={handleChange}
          value={formData.department}
        />

        <FormLabel>Employee Position</FormLabel>
        <Input
          type="text"
          placeholder="Enter Employee Position"
          name="post"
          id="post"
          onChange={handleChange}
          value={formData.post}
        />

        <FormLabel>Employee Salary</FormLabel>
        <Input
          type="number"
          placeholder="Enter Employee Salary"
          name="salary"
          id="salary"
          onChange={handleChange}
          value={formData.salary}
        />

        <Button colorScheme="black" variant="outline" type="submit">
          Submit
        </Button>
      </FormControl>
    </form>
  );
};
export default EmployeeForm;
