import {
  List,
  Datagrid,
  TextField,
  DateField,
  NumberField,
  Show,
  SimpleShowLayout,
  useRecordContext,
  useNotify,
  useRefresh,
  Button,
} from "react-admin";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField as MuiTextField,
  Button as MuiButton,
  Chip,
} from "@mui/material";
import { Undo as UndoIcon } from "@mui/icons-material";
import { useState } from "react";
import dataProvider from "../providers/dataProvider";

const StatusField = () => {
  const record = useRecordContext();
  if (!record) return null;

  const colorMap: Record<string, "success" | "error" | "warning" | "default"> = {
    completed: "success",
    failed: "error",
    refunded: "warning",
    pending: "default",
  };

  return (
    <Chip
      label={record.status}
      size="small"
      color={colorMap[record.status] || "default"}
    />
  );
};

const RefundButton = () => {
  const record = useRecordContext();
  const notify = useNotify();
  const refresh = useRefresh();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");

  if (!record || record.status !== "completed") return null;

  const handleRefund = async () => {
    try {
      const gameId = localStorage.getItem("selectedGameId") || "";
      await (dataProvider as unknown as { refundPayment: (gameId: string, paymentId: string, reason: string) => Promise<unknown> }).refundPayment(gameId, String(record.id), reason);
      notify("환불 처리 완료", { type: "success" });
      setOpen(false);
      setReason("");
      refresh();
    } catch {
      notify("환불 처리 실패", { type: "error" });
    }
  };

  return (
    <>
      <Button label="환불" onClick={() => setOpen(true)}>
        <UndoIcon />
      </Button>
      <Dialog open={open} onClose={() => setOpen(false)}>
        <DialogTitle>환불 처리</DialogTitle>
        <DialogContent>
          <MuiTextField
            label="환불 사유"
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            fullWidth
            multiline
            rows={3}
            sx={{ mt: 1 }}
          />
        </DialogContent>
        <DialogActions>
          <MuiButton onClick={() => setOpen(false)}>취소</MuiButton>
          <MuiButton onClick={handleRefund} color="error" disabled={!reason}>
            환불 확인
          </MuiButton>
        </DialogActions>
      </Dialog>
    </>
  );
};

export const PaymentList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="transaction_id" label="거래 ID" />
      <TextField source="store" label="스토어" />
      <NumberField source="amount" label="금액" />
      <TextField source="currency" label="통화" />
      <StatusField />
      <DateField source="created_at" label="결제일" showTime />
      <RefundButton />
    </Datagrid>
  </List>
);

export const PaymentShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="결제 ID" />
      <TextField source="user_id" label="유저 ID" />
      <TextField source="product_id" label="상품 ID" />
      <TextField source="store" label="스토어" />
      <TextField source="transaction_id" label="거래 ID" />
      <NumberField source="amount" label="금액" />
      <TextField source="currency" label="통화" />
      <TextField source="status" label="상태" />
      <TextField source="refund_reason" label="환불 사유" />
      <DateField source="verified_at" label="검증일" showTime />
      <DateField source="created_at" label="결제일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
