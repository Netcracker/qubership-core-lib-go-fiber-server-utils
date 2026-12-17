package fiberserver

import (
	"bytes"
	"context"
	"fmt"

	"github.com/netcracker/qubership-core-lib-go/v3/context-propagation/baseproviders/tenant"
	"github.com/netcracker/qubership-core-lib-go/v3/context-propagation/baseproviders/xchannelrequestid"
	"github.com/netcracker/qubership-core-lib-go/v3/context-propagation/baseproviders/xrequestid"
	"github.com/netcracker/qubership-core-lib-go/v3/logging"
)

const emptyValue = "-"

func init() {
	logging.DefaultFormat.SetMessageFormat(platformMessageFmt)
}

func platformMessageFmt(r *logging.Record, b *bytes.Buffer, color int, lvl string) (int, error) {
	timeFormat := "2006-01-02T15:04:05.000"
	return fmt.Fprintf(b, "[%s] [%s] [request_id=%s] [tenant_id=%s] [thread=%s] [class=%s] [x_channel_request_id=%s] %s",
		r.Time.Format(timeFormat),
		lvl,
		getRequestId(r.Ctx),
		getTenantId(r.Ctx),
		getContextIdentifier(r.Ctx),
		logging.ConstructCallerValueByRecord(r),
		getXChannelRequestId(r.Ctx),
		logging.JoinStringsWithSpace(logging.AssembleDefaultCustomLogFields(r.Ctx), r.Message),
	)
}

func getContextIdentifier(_ context.Context) string {
	return emptyValue
}

func getRequestId(ctx context.Context) string {
	if ctx != nil {
		if requestId, ok := ctx.Value(xrequestid.X_REQUEST_ID_COTEXT_NAME).(xrequestid.XRequestId); ok {
			return requestId.GetRequestId()
		}
	}
	return emptyValue
}

func getTenantId(ctx context.Context) string {
	if ctx != nil {
		if tenantId, ok := ctx.Value(tenant.TenantContextName).(tenant.TenantContextObject); ok {
			return tenantId.GetTenant()
		}
	}
	return emptyValue
}

func getXChannelRequestId(ctx context.Context) string {
	if ctx != nil {
		if channelRequestId, ok := ctx.Value(xchannelrequestid.X_CHANNEL_REQUEST_ID_CONTEXT_NAME).(xchannelrequestid.XChannelRequestId); ok {
			return channelRequestId.GetChannelRequestId()
		}
	}
	return emptyValue
}
