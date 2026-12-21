import { EyeOutlined, MoreOutlined, PlusOutlined } from '@ant-design/icons'
import { App, Button, Dropdown, Flex, Select, Table, type MenuProps, type TableColumnsType } from 'antd'
import dayjs from 'dayjs'
import { useEffect, useState } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { errorMessage, listParcels, PARCEL_STATUSES, type Parcel, type ParcelStatus } from '../api'
import StatusTag from '../components/StatusTag'
import { useChangeStatus } from '../hooks/useChangeStatus'

const PAGE_SIZE = 10

export default function ParcelListPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const location = useLocation()

  // หน้าและตัวกรองอยู่ใน URL จึง refresh หรือกดย้อนกลับแล้วยังอยู่ที่เดิม
  const [searchParams, setSearchParams] = useSearchParams()
  const page = Math.max(1, Math.floor(Number(searchParams.get('page'))) || 1)
  const status = PARCEL_STATUSES.find((s) => s === searchParams.get('status'))

  const [parcelData, setParcelData] = useState({ items: [] as Parcel[], total: 0 })
  const [parcelMgt, setParcelMgt] = useState({ is_loading: true, is_failed: false, reload_count: 0 })

  const goTo = (nextPage: number, nextStatus?: ParcelStatus, replace = false) => {
    const params: Record<string, string> = {}
    if (nextStatus) params.status = nextStatus
    if (nextPage > 1) params.page = String(nextPage)
    setSearchParams(params, { replace })
  }

  const reload = () => setParcelMgt((prev) => ({ ...prev, reload_count: prev.reload_count + 1 }))
  const { changeStatus, savingId } = useChangeStatus(reload)

  useEffect(() => {
    // เปลี่ยนตัวกรองเร็วๆ คำตอบเก่าอาจมาทีหลัง ถ้าไม่ใช่รอบล่าสุดให้ทิ้ง
    let isLatest = true
    const load = async () => {
      setParcelMgt((prev) => ({ ...prev, is_loading: true, is_failed: false }))
      try {
        const result = await listParcels({ page, pageSize: PAGE_SIZE, status })
        if (!isLatest) return
        setParcelData({ items: result.items, total: result.total })
        // หน้านี้ไม่มีข้อมูลแล้ว เช่น เปลี่ยนสถานะแถวสุดท้ายของหน้า ให้ไปหน้าสุดท้ายที่มี
        if (result.items.length === 0 && page > 1) {
          goTo(Math.max(1, Math.ceil(result.total / PAGE_SIZE)), status, true)
        }
      } catch (error) {
        if (!isLatest) return
        message.error(errorMessage(error))
        setParcelData({ items: [], total: 0 })
        setParcelMgt((prev) => ({ ...prev, is_failed: true }))
      } finally {
        if (isLatest) setParcelMgt((prev) => ({ ...prev, is_loading: false }))
      }
    }
    void load()
    return () => {
      isLatest = false
    }
    // goTo และ message ไม่ต้องอยู่ในรายการ เพราะไม่ได้ทำให้ข้อมูลที่ต้องโหลดเปลี่ยน
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [page, status, parcelMgt.reload_count])

  const rowMenu = (parcel: Parcel): MenuProps['items'] => [
    {
      key: 'view',
      icon: <EyeOutlined />,
      label: 'ดูรายละเอียด',
      onClick: () => navigate(`/parcels/${parcel.id}`, { state: { from: location.search } }),
    },
    ...(parcel.allowed_next_statuses.length > 0 ? [{ type: 'divider' as const }] : []),
    ...parcel.allowed_next_statuses.map((next) => ({
      key: next,
      danger: next === 'CANCELLED',
      label: next === 'CANCELLED' ? 'ยกเลิกพัสดุ' : `เปลี่ยนเป็น ${next}`,
      onClick: () => changeStatus(parcel, next),
    })),
  ]

  const columns: TableColumnsType<Parcel> = [
    { title: 'Tracking', dataIndex: 'tracking_number' },
    { title: 'ผู้ส่ง', dataIndex: 'sender_name', ellipsis: true },
    { title: 'ผู้รับ', dataIndex: 'receiver_name', ellipsis: true },
    { title: 'ที่อยู่', dataIndex: 'destination', ellipsis: true },
    { title: 'สถานะ', dataIndex: 'status', render: (value: ParcelStatus) => <StatusTag status={value} /> },
    {
      title: 'สร้างเมื่อ',
      dataIndex: 'created_at',
      render: (value: string) => dayjs(value).format('DD/MM/YYYY HH:mm'),
    },
    {
      key: 'actions',
      width: 64,
      render: (_, parcel) => (
        <Dropdown menu={{ items: rowMenu(parcel) }} trigger={['click']} disabled={savingId !== null}>
          <Button
            type="text"
            icon={<MoreOutlined />}
            loading={savingId === parcel.id}
            aria-label={`เมนูของ ${parcel.tracking_number}`}
          />
        </Dropdown>
      ),
    },
  ]

  return (
    <Flex vertical gap="middle">
      <Flex justify="space-between" gap="small" wrap>
        <Select<ParcelStatus | 'ALL'>
          aria-label="กรองตามสถานะ"
          style={{ width: 200 }}
          value={status ?? 'ALL'}
          onChange={(value) => goTo(1, value === 'ALL' ? undefined : value)}
          options={[
            { value: 'ALL', label: 'ทุกสถานะ' },
            ...PARCEL_STATUSES.map((s) => ({ value: s, label: s })),
          ]}
        />
        <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate('/parcels/new', { state: { from: location.search } })}>
          สร้างพัสดุ
        </Button>
      </Flex>
      <Table
        rowKey="id"
        columns={columns}
        dataSource={parcelData.items}
        loading={parcelMgt.is_loading}
        scroll={{ x: 900 }}
        locale={{
          emptyText: parcelMgt.is_failed ? (
            <Button onClick={reload}>โหลดข้อมูลไม่สำเร็จ ลองใหม่</Button>
          ) : (
            'ไม่มีพัสดุ'
          ),
        }}
        pagination={{
          current: page,
          pageSize: PAGE_SIZE,
          total: parcelData.total,
          showSizeChanger: false,
          showTotal: (total) => `ทั้งหมด ${total} รายการ`,
          onChange: (nextPage) => goTo(nextPage, status),
        }}
      />
    </Flex>
  )
}
