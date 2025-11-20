import { Employee } from "@/employee/employee";
import axios from "axios";

export async function getEmployeesAPI(): Promise<Employee[]> {
  const getResponse = await axios.get("/api/employees");
  return getResponse.data;
}

export async function createEmployeeAPI(employee: Employee): Promise<void> {
  await axios.post("/api/employees", employee);
}

export async function getEmployeeAPI(id: string): Promise<Employee> {
  const getEmployeeResponse = await axios.get(`/api/employees/${id}`);
  return getEmployeeResponse.data;
}

export async function updateEmployeeAPI(
  employee: Employee,
  id: string
): Promise<void> {
  await axios.put(`/api/employees/${id}`, employee);
}

export async function deleteEmployeeAPI(id: string): Promise<void> {
  await axios.delete(`/api/employees/${id}`);
}
