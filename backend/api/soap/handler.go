package soap

import (
	"encoding/xml"
	"io"
	"net/http"

	"network_hw/backend/storage"
)

type SoapHandler struct {
	store *storage.ShardedStorage
}

func NewSoapHandler(store *storage.ShardedStorage) *SoapHandler {
	return &SoapHandler{store: store}
}

// Minimal SOAP Envelopes
type Envelope struct {
	XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    Body     `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type Body struct {
	AddNoteRequest    *AddNoteRequest    `xml:"AddNoteRequest,omitempty"`
	GetNoteRequest    *GetNoteRequest    `xml:"GetNoteRequest,omitempty"`
	ListNotesRequest  *ListNotesRequest  `xml:"ListNotesRequest,omitempty"`
	UpdateNoteRequest *UpdateNoteRequest `xml:"UpdateNoteRequest,omitempty"`
	DeleteNoteRequest *DeleteNoteRequest `xml:"DeleteNoteRequest,omitempty"`

	AddNoteResponse    *NoteResponse      `xml:"AddNoteResponse,omitempty"`
	GetNoteResponse    *NoteResponse      `xml:"GetNoteResponse,omitempty"`
	ListNotesResponse  *ListNotesResponse `xml:"ListNotesResponse,omitempty"`
	UpdateNoteResponse *NoteResponse      `xml:"UpdateNoteResponse,omitempty"`
	DeleteNoteResponse *EmptyResponse     `xml:"DeleteNoteResponse,omitempty"`
	Fault              *Fault             `xml:"Fault,omitempty"`
}

type AddNoteRequest struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
}

type GetNoteRequest struct {
	Id string `xml:"id"`
}

type ListNotesRequest struct{}

type UpdateNoteRequest struct {
	Id          string `xml:"id"`
	Description string `xml:"description"`
}

type DeleteNoteRequest struct {
	Id string `xml:"id"`
}

type Note struct {
	Id          string `xml:"id"`
	Title       string `xml:"title"`
	Description string `xml:"description"`
}

type NoteResponse struct {
	Note Note `xml:"note"`
}

type ListNotesResponse struct {
	Notes []Note `xml:"notes>note"`
}

type EmptyResponse struct{}

type Fault struct {
	FaultCode   string `xml:"faultcode"`
	FaultString string `xml:"faultstring"`
}

func (h *SoapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.sendFault(w, "Server", "Failed to read request")
		return
	}

	var reqEnv Envelope
	if err := xml.Unmarshal(bodyBytes, &reqEnv); err != nil {
		h.sendFault(w, "Client", "Invalid XML")
		return
	}

	var respBody Body

	if reqEnv.Body.AddNoteRequest != nil {
		req := reqEnv.Body.AddNoteRequest
		note, err := h.store.AddNote(req.Title, req.Description)
		if err != nil {
			h.sendFault(w, "Server", err.Error())
			return
		}
		respBody.AddNoteResponse = &NoteResponse{Note: Note{Id: note.Id, Title: note.Title, Description: note.Description}}
	} else if reqEnv.Body.GetNoteRequest != nil {
		req := reqEnv.Body.GetNoteRequest
		note, err := h.store.GetNote(req.Id)
		if err != nil {
			h.sendFault(w, "Server", err.Error())
			return
		}
		respBody.GetNoteResponse = &NoteResponse{Note: Note{Id: note.Id, Title: note.Title, Description: note.Description}}
	} else if reqEnv.Body.ListNotesRequest != nil {
		notes, err := h.store.ListNotes()
		if err != nil {
			h.sendFault(w, "Server", err.Error())
			return
		}
		var soapNotes []Note
		for _, n := range notes {
			soapNotes = append(soapNotes, Note{Id: n.Id, Title: n.Title, Description: n.Description})
		}
		respBody.ListNotesResponse = &ListNotesResponse{Notes: soapNotes}
	} else if reqEnv.Body.UpdateNoteRequest != nil {
		req := reqEnv.Body.UpdateNoteRequest
		note, err := h.store.UpdateNote(req.Id, req.Description)
		if err != nil {
			h.sendFault(w, "Server", err.Error())
			return
		}
		respBody.UpdateNoteResponse = &NoteResponse{Note: Note{Id: note.Id, Title: note.Title, Description: note.Description}}
	} else if reqEnv.Body.DeleteNoteRequest != nil {
		req := reqEnv.Body.DeleteNoteRequest
		err := h.store.DeleteNote(req.Id)
		if err != nil {
			h.sendFault(w, "Server", err.Error())
			return
		}
		respBody.DeleteNoteResponse = &EmptyResponse{}
	} else {
		h.sendFault(w, "Client", "Unknown request")
		return
	}

	respEnv := Envelope{Body: respBody}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	xml.NewEncoder(w).Encode(respEnv)
}

func (h *SoapHandler) sendFault(w http.ResponseWriter, code, msg string) {
	respEnv := Envelope{
		Body: Body{
			Fault: &Fault{
				FaultCode:   code,
				FaultString: msg,
			},
		},
	}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	xml.NewEncoder(w).Encode(respEnv)
}
