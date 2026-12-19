package share

import "github.com/xtls/xray-core/infra/conf"

// buildHy2FinalMask builds Hysteria2 QUIC hop / bandwidth / salamander mask (shared by URI and Clash).
func buildHy2FinalMask(up, down, ports string, hopInterval *int32, obfsType, obfsPassword string) (*conf.FinalMask, error) {
	var quicParams *conf.QuicParamsConfig
	var udpMasks []conf.Mask
	if up != "" || down != "" || ports != "" {
		quicParams = &conf.QuicParamsConfig{}
		if up != "" || down != "" {
			quicParams.Congestion = "brutal"
		}
		if up != "" {
			quicParams.BrutalUp = conf.Bandwidth(up)
		}
		if down != "" {
			quicParams.BrutalDown = conf.Bandwidth(down)
		}
		if ports != "" {
			// Preserve the original port expression until the importer validates
			// this slot. Returning a parse error here would drop a whole line.
			raw, err := convertJsonToRawMessage(struct {
				Mode        string `json:"mode"`
				RemotePorts string `json:"remotePorts"`
				Interval    *int32 `json:"interval,omitempty"`
			}{"intervalLocal,intervalRemote", ports, hopInterval})
			if err != nil {
				return nil, err
			}
			udpMasks = append(udpMasks, conf.Mask{Type: "udphop", Settings: &raw})
		}
	}

	if obfsType == "salamander" && obfsPassword != "" {
		obfs := conf.Mask{Type: "salamander"}
		salamander := &conf.Salamander{Password: obfsPassword}
		salamanderRawMessage, err := convertJsonToRawMessage(salamander)
		if err != nil {
			return nil, err
		}
		obfs.Settings = &salamanderRawMessage
		udpMasks = append(udpMasks, obfs)
	}

	if quicParams == nil && len(udpMasks) == 0 {
		return nil, nil
	}
	return &conf.FinalMask{QuicParams: quicParams, Udp: udpMasks}, nil
}
