import {
  Describe,
  min,
  nonempty,
  number,
  object,
  refine,
  string,
} from "superstruct";

export interface Employee {
  id: string;
  name: string;
  phone: number;
  department: string;
  post: string;
  salary: number;
}

const phoneSchema = refine(number(), "phoneRange", (phone) => {
  const strPhone = phone.toString();
  if (strPhone.length < 10 || strPhone.length > 12) {
    return "Phone number should be 10-12 digits long";
  }
  return true;
});

export const employeeSchema: Describe<Employee> = object({
  id: nonempty(string()),
  name: nonempty(string()),
  phone: phoneSchema,
  department: nonempty(string()),
  post: nonempty(string()),
  salary: min(number(), 1),
});
