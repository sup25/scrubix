export interface RedactionEvent {
  id: string;
  auditLogId: string;
  fieldType: string;
  occurrences: number;
  model: string;
  provider: string;
  createdAt: string;
}

export interface RedactionsTableProps {
  events: RedactionEvent[];
}
