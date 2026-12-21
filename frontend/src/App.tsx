import { App as AntdApp, ConfigProvider, Layout, Typography } from 'antd'
import thTH from 'antd/locale/th_TH'
import { BrowserRouter, Link, Navigate, Route, Routes } from 'react-router-dom'
import ParcelCreatePage from './pages/ParcelCreatePage'
import ParcelDetailPage from './pages/ParcelDetailPage'
import ParcelListPage from './pages/ParcelListPage'

export default function App() {
  return (
    <ConfigProvider locale={thTH}>
      {/* AntdApp ทำให้ message และ modal เรียกใช้จากหน้าไหนก็ได้ผ่าน App.useApp() */}
      <AntdApp>
        <BrowserRouter>
          <Layout style={{ minHeight: '100vh' }}>
            <Layout.Content style={{ width: '100%', maxWidth: 1200, margin: '0 auto', padding: 24 }}>
              <Typography.Title level={3}>
                <Link to="/parcels">Parcel Tracker</Link>
              </Typography.Title>
              <Routes>
                <Route path="/parcels" element={<ParcelListPage />} />
                <Route path="/parcels/new" element={<ParcelCreatePage />} />
                <Route path="/parcels/:id" element={<ParcelDetailPage />} />
                <Route path="*" element={<Navigate to="/parcels" replace />} />
              </Routes>
            </Layout.Content>
          </Layout>
        </BrowserRouter>
      </AntdApp>
    </ConfigProvider>
  )
}
